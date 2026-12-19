#!/usr/bin/env python3
"""Read-only pre-flight checks for /ops-publish, /ops-archive and /ops-review.

Exit codes: 0 pass, 1 blocked, 2 usage error. Nothing is written.
"""

from __future__ import annotations

import argparse
import json
import re
import shutil
import subprocess
import sys
from pathlib import Path

CHECK_DIR = Path(__file__).resolve().parent
VALIDATOR_DIR = CHECK_DIR.parent / "validator"
PLATFORM_ROOT = CHECK_DIR.parent.parent
WORKSPACE = PLATFORM_ROOT.parents[1]

for _import_path in (CHECK_DIR, VALIDATOR_DIR):
    if str(_import_path) not in sys.path:
        sys.path.insert(0, str(_import_path))

import consistency  # noqa: E402  (sys.path bootstrapped above)
import status  # noqa: E402

EXIT_OK = 0
EXIT_BLOCKED = 1
EXIT_USAGE = 2

VERSION = re.compile(r"^\d+\.\d+\.\d+$")
TEXT_SUFFIXES = {".md", ".json", ".yaml", ".yml", ".py", ".ps1", ".sql", ".go", ".ts", ".vue", ".html", ".js"}
SKIP_DIRS = {".git", "node_modules", "outputs", "dist", "bin", "__pycache__", ".venv", ".agents-cache"}


def _usage(message: str) -> int:
    print(f"usage error: {message}", file=sys.stderr)
    return EXIT_USAGE


def _git(*args: str) -> tuple[int, str]:
    try:
        proc = subprocess.run(
            ["git", *args],
            cwd=str(WORKSPACE),
            capture_output=True,
            text=True,
            encoding="utf-8",
            errors="replace",
            timeout=120,
        )
    except (OSError, subprocess.SubprocessError) as exc:
        return 1, str(exc)
    return proc.returncode, proc.stdout


def _porcelain() -> list[str]:
    _code, output = _git("status", "--porcelain")
    return [line for line in output.splitlines() if line.strip()]


def _entry_path(line: str) -> str:
    path = line[3:]
    if " -> " in path:
        path = path.split(" -> ", 1)[1]
    return path.strip().strip('"')


def _run_quick_gate() -> tuple[bool, str]:
    script = CHECK_DIR / "check.ps1"
    shell = shutil.which("powershell") or shutil.which("pwsh")
    if shell is None or not script.exists():
        return False, "quick gate unavailable (powershell / check.ps1 missing)"
    try:
        proc = subprocess.run(
            [shell, "-NoProfile", "-File", str(script), "-Quick"],
            cwd=str(WORKSPACE),
            capture_output=True,
            text=True,
            encoding="utf-8",
            errors="replace",
            timeout=600,
        )
    except (OSError, subprocess.SubprocessError) as exc:
        return False, f"quick gate error: {exc}"
    summary = [
        line.strip()
        for line in proc.stdout.splitlines()
        if line.startswith("[check] ok") or line.startswith("OK ") or line.startswith("FAILED")
    ]
    detail = " | ".join(summary[-2:]) if summary else f"exit {proc.returncode}"
    return proc.returncode == 0, detail


def _design_refs() -> list[str]:
    """Every design referenced by a card must exist and be active."""
    blocking: list[str] = []
    for path in sorted(consistency.REQ_DIR.glob("[0-9][0-9][0-9]_*.md")):
        meta, _tasks, _errors = consistency.parse_card(path)
        design = (meta.get("design") or "").strip()
        if not design or design == "—":
            continue
        state = status._design_meta(design).get("status", "")
        if state != "active":
            blocking.append(f"{path.name} -> {design} ({state or 'missing'})")
    return blocking


def cmd_publish(args: argparse.Namespace) -> int:
    version = args.version or ""
    if not VERSION.match(version):
        return _usage(f"版本号必须是 X.Y.Z，收到 {version!r}")
    tag = "v" + version
    rows: list[tuple[str, bool, str]] = []

    dirty = _porcelain()
    rows.append(("worktree", not dirty, "干净" if not dirty else f"{len(dirty)} 个未提交改动"))

    quick_ok, quick_detail = _run_quick_gate()
    rows.append(("quick", quick_ok, quick_detail))

    _code, tags = _git("tag", "--list", tag)
    tag_exists = bool(tags.strip())
    rows.append(("tag " + tag, not tag_exists, "已存在" if tag_exists else "不存在"))

    design_blockers = _design_refs()
    rows.append(("designs", not design_blockers, "全部 active" if not design_blockers else f"{len(design_blockers)} 处非 active"))

    passed = all(ok for _name, ok, _detail in rows)
    print(("[ok] " if passed else "[fail] ") + f"publish {tag}")
    for name, ok, detail in rows:
        print(f"  [{'ok' if ok else 'fail'}] {name:<12} {detail}")
    if dirty:
        print("  未提交改动：")
        for line in dirty:
            print(f"    {line}")
    if design_blockers:
        print("  设计引用不满足：")
        for item in design_blockers:
            print(f"    {item}")
    return EXIT_OK if passed else EXIT_BLOCKED


def _iter_text_files() -> list[Path]:
    files: list[Path] = []
    for path in sorted(WORKSPACE.rglob("*")):
        if not path.is_file():
            continue
        parts = path.relative_to(WORKSPACE).parts
        if any(part in SKIP_DIRS for part in parts):
            continue
        if path.suffix.lower() not in TEXT_SUFFIXES:
            continue
        files.append(path)
    return files


def _references(rel_target: str, target: Path) -> list[tuple[str, int, str]]:
    hits: list[tuple[str, int, str]] = []
    for path in _iter_text_files():
        if path == target:
            continue
        rel = path.relative_to(WORKSPACE).as_posix()
        if "/archive/" in rel:
            continue
        try:
            text = path.read_text(encoding="utf-8")
        except (OSError, UnicodeDecodeError):
            continue
        for number, line in enumerate(text.splitlines(), start=1):
            if rel_target in line:
                hits.append((rel, number, line.strip()[:160]))
    return hits


def cmd_archive(args: argparse.Namespace) -> int:
    if not args.dry_run:
        return _usage("本命令只支持 --dry-run；写动作仍由 /ops-archive 会话执行")
    raw = Path(args.path)
    target = (raw if raw.is_absolute() else WORKSPACE / raw).resolve()
    if not target.exists():
        return _usage(f"目标不存在：{target}")
    try:
        rel = target.relative_to(WORKSPACE.resolve()).as_posix()
    except ValueError:
        return _usage(f"目标不在工作区内：{target}")
    if not rel.startswith("AGENTS.d/"):
        return _usage(f"目标必须在 AGENTS.d/ 下：{rel}")

    before = _porcelain()
    hits = _references(rel, target)
    after = _porcelain()
    if before != after:
        print("[fail] archive 预检期间工作树发生变化，拒绝输出预览")
        return EXIT_BLOCKED

    if "/archive/" in rel:
        return _usage(f"目标已在归档目录：{rel}")
    if args.target:
        dimension = args.target
    elif rel.startswith("AGENTS.d/agent/"):
        dimension = "agent"
    elif rel.startswith("AGENTS.d/project/"):
        dimension = "project"
    elif rel.startswith("AGENTS.d/workspace/"):
        dimension = "workspace"
    else:
        return _usage("requirements/decisions 归档请显式传 --target agent|project|workspace")

    move_target = f"AGENTS.d/{dimension}/archive/" + target.name
    passed = not hits
    print(("[ok] " if passed else "[fail] ") + f"archive {rel} (--dry-run, 零写入)")
    print(f"  引用命中：{len(hits)} 处" + ("" if hits else "（无，可归档）"))
    for rel_file, number, line in hits:
        print(f"    {rel_file}:{number}  {line}")
    print("  改写预览：")
    print("    status: -> archived")
    print("    superseded_by: -> <新路径或 —>")
    print(f"  移动目标：{move_target}")
    if hits:
        print("  结论：仍有引用，先清理引用再归档（/ops-archive）")
    return EXIT_OK if passed else EXIT_BLOCKED


def _manifest_owner(path: Path) -> tuple[str, str]:
    directory = path if path.is_dir() else path.parent
    boundary = PLATFORM_ROOT.resolve()
    while True:
        manifest = directory / "00_manifest.json"
        if manifest.exists():
            try:
                data = json.loads(manifest.read_text(encoding="utf-8"))
            except (OSError, ValueError):
                return "", ""
            try:
                rel_dir = directory.relative_to(boundary).as_posix()
            except ValueError:
                rel_dir = "<platform>"
            return ("" if rel_dir in {"", "."} else rel_dir) or "<platform>", str(data.get("owner", ""))
        if directory == boundary or directory == directory.parent:
            return "", ""
        directory = directory.parent


def _attribute(rel: str) -> tuple[str, str]:
    if rel.startswith("project/"):
        domain, owner = _manifest_owner(WORKSPACE / rel)
        return (domain or "project", owner or "—")
    if rel.startswith("AGENTS.d/requirements/"):
        return "requirement", "lead"
    if rel.startswith("AGENTS.d/project/platform/design/"):
        meta = status._design_meta(rel[len("AGENTS.d/project/platform/"):])
        return "design", meta.get("owner", "") or "—"
    if rel.startswith("AGENTS.d/project/platform/spec/"):
        return "spec", "lead"
    if rel == "AGENTS.d/decisions/decision.md":
        return "platform decision", "lead"
    if rel.startswith("AGENTS.d/project/platform/release_"):
        return "release", "release"
    if rel.startswith("AGENTS.d/agent/"):
        return "agent", "lead"
    if "/archive/" in rel:
        return "archive (read-only)", "—"
    if rel == "AGENTS.md":
        return "root entry", "lead"
    if rel.startswith(".agents/skills/"):
        return "command skill", "—"
    return "unregistered", "—"


def cmd_review(_args: argparse.Namespace) -> int:
    entries = _porcelain()
    rows: list[tuple[str, str, str, str]] = []
    unregistered = 0
    for line in entries:
        code = line[:2].strip() or "?"
        rel = _entry_path(line)
        domain, owner = _attribute(rel)
        if domain == "unregistered":
            unregistered += 1
        rows.append((code, rel, domain, owner))

    print(f"[ok] review {len(rows)} 个改动文件")
    for code, rel, domain, owner in rows:
        print(f"  {code:<2} {rel:<62} {domain:<22} owner={owner}")
    if not rows:
        print("  （工作树干净）")
    if unregistered:
        print(f"  注意：{unregistered} 个文件没有归属（不在已登记命名空间内）")
    return EXIT_OK


def _configure_stdio() -> None:
    for stream in (sys.stdout, sys.stderr):
        if hasattr(stream, "reconfigure"):
            try:
                stream.reconfigure(encoding="utf-8", newline="\n")
            except (ValueError, OSError):
                pass


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Read-only pre-flight checks for ops commands")
    sub = parser.add_subparsers(dest="command", required=True)

    publish = sub.add_parser("publish", help="gate /ops-publish")
    publish.add_argument("--version", required=True, help="X.Y.Z")

    archive = sub.add_parser("archive", help="dry-run gate for /ops-archive")
    archive.add_argument("path", help="target path under AGENTS.d/")
    archive.add_argument("--dry-run", action="store_true", help="required; writes stay with /ops-archive")
    archive.add_argument("--target", choices=["agent", "project", "workspace"], help="dimension archive when path is not under a dimension")

    sub.add_parser("review", help="changed files and their owners")

    _configure_stdio()
    args = parser.parse_args(argv)
    if args.command == "publish":
        return cmd_publish(args)
    if args.command == "archive":
        return cmd_archive(args)
    return cmd_review(args)


if __name__ == "__main__":
    sys.exit(main())
