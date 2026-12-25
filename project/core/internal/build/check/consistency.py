#!/usr/bin/env python3
"""Validate requirement cards and keep the generated index in sync."""

from __future__ import annotations

import argparse
import json
import re
import sys
from datetime import date, datetime
from pathlib import Path

WORKSPACE = Path(__file__).resolve().parents[5]
REQ_DIR = WORKSPACE / "AGENTS.d/requirements"
ARCHIVE_DIR = REQ_DIR / "archive"
INDEX = REQ_DIR / "index.md"
SCOPE_ROOT = WORKSPACE / "AGENTS.d/rules/workspace"

STATUS = {"accepted", "doing", "done", "dropped"}
PRIORITY = {"p0", "p1", "p2"}
TASK_STATUS = {"open", "doing", "blocked", "done"}
ROLES = {"lead", "dev", "review", "release", "human"}
TARGETS = {"agent", "project", "workspace"}
DESIGN_STATUS = {"draft", "active", "superseded", "archived"}
TASK = re.compile(r"^- \[( |x)\] (.+?)(?:\s*\|\s*(.*))?$")
CARD = re.compile(r"^(\d{3})_[a-z0-9]+\.md$")
ISO_DATE = re.compile(r"^\d{4}-\d{2}-\d{2}$")
TASK_REF = re.compile(r"^\d{3}$")
HEADER = re.compile(
    r"^(status|owner|batch|labels|priority|updated|targets|hats|actions|hold|depends|scope|source|design): (.*)$"
)
DESIGN_HEADER = re.compile(r"^(status|owner|updated|scope|requirements|superseded_by): (.*)$")
BATCH = re.compile(r"^B\d{2}$")
LEGACY_BATCHES = {"B00", "B01", "B02", "B03", "B04", "B05"}
CONSTRAINED_MIN = 6
HOT_FILES = {"index.md", "makefile", "execution.md", "layout.md"}
DOC_LINK = re.compile(r"\[[^\]]*\]\(([^)\s]+)(?:\s+\"[^\"]*\")?\)")
DOC_FENCE = re.compile(r"^\s*(`{3}|~~~)")
DOC_SKIP_DIRS = {"raw", "archive", "_archive"}


def split_list(value: str) -> list[str]:
    parts = re.split(r"[,，、\s]+", value)
    result = []
    for part in parts:
        token = part.strip().strip("`").strip()
        token = token.split("§")[0].strip().strip("`")
        if not token or token == "—":
            continue
        result.append(token)
    return result


RULES_STATUS = {"draft", "active", "frozen", "archived"}
RULE_HEADER = re.compile(r"^(status|owner|scope|enforced_by|updated): (.*)$")


def iter_cards(include_archive: bool = True) -> list[Path]:
    """Cards under requirements/ plus archived cards, active cards first."""
    paths = sorted(REQ_DIR.glob("[0-9][0-9][0-9]_*.md"))
    if include_archive and ARCHIVE_DIR.exists():
        paths.extend(sorted(ARCHIVE_DIR.glob("[0-9][0-9][0-9]_*.md")))
    return paths


def design_path(rel: str) -> Path:
    """Card design refs are binding rule paths relative to rules/workspace/."""
    return SCOPE_ROOT / rel


def read_rule_meta(path: Path) -> dict[str, str]:
    meta: dict[str, str] = {}
    try:
        lines = path.read_text(encoding="utf-8").splitlines()
    except OSError:
        return meta
    if not lines or lines[0].strip() != "<!--":
        return meta
    for line in lines[1:]:
        if line.strip() == "-->":
            break
        match = RULE_HEADER.match(line.strip())
        if match:
            meta[match.group(1)] = match.group(2).strip()
    return meta


def check_rules(errors: list[str]) -> None:
    """Every rule file carries a header; its scope must match its directory."""
    if not SCOPE_ROOT.exists():
        errors.append("AGENTS.d/rules/workspace missing")
        return
    for path in sorted(SCOPE_ROOT.rglob("*.md")):
        rel = path.relative_to(SCOPE_ROOT)
        if "_archive" in rel.parts:
            continue
        name = "rules/workspace/" + rel.as_posix()
        meta = read_rule_meta(path)
        if not meta:
            errors.append(f"{name}: missing front matter")
            continue
        for key in ("status", "owner", "scope", "updated"):
            if not meta.get(key):
                errors.append(f"{name}: front matter missing '{key}'")
        if meta.get("status") and meta["status"] not in RULES_STATUS:
            errors.append(f"{name}: invalid status '{meta['status']}'")
        expected = "workspace/" + rel.parent.as_posix() if rel.parent.as_posix() != "." else "workspace"
        if meta.get("scope") and meta["scope"] != expected:
            errors.append(f"{name}: scope '{meta['scope']}' must be '{expected}'")
        if meta.get("updated") and not ISO_DATE.match(meta["updated"]):
            errors.append(f"{name}: invalid 'updated' {meta['updated']!r}; expected YYYY-MM-DD")


def check_project_mirror(errors: list[str]) -> None:
    """Every top-level dir under project/ has a scope under rules/workspace/project/."""
    project_root = WORKSPACE / "project"
    mirror_root = SCOPE_ROOT / "project"
    if not project_root.exists():
        errors.append("project/ missing")
        return
    expected = {
        path.name
        for path in project_root.iterdir()
        if path.is_dir()
        and not path.name.startswith(".")
        and path.name not in {"dist", "data", "bin", "node_modules"}
    }
    actual: set[str] = set()
    if mirror_root.exists():
        actual = {
            path.name
            for path in mirror_root.iterdir()
            if path.is_dir() and path.name != "_archive" and not path.name.startswith(".")
        }
    for name in sorted(expected - actual):
        errors.append(f"rule scope missing for AGENTS.d/rules/workspace/project/{name}")
    for name in sorted(actual - expected):
        errors.append(f"rule scope without project dir: AGENTS.d/rules/workspace/project/{name}")
    for path in sorted(mirror_root.rglob("*")):
        if not path.is_dir():
            continue
        rel = path.relative_to(mirror_root)
        if len(rel.parts) <= 1 or "_archive" in rel.parts:
            continue
        if not (project_root / Path(*rel.parts)).exists():
            errors.append(f"rule scope without project dir: {path.relative_to(WORKSPACE).as_posix()}")
    skipped = {"node_modules", "dist", "__pycache__", ".git"}
    allowed_prefixes = ("core/internal", "core/api", "core/frontend", "core/docs", "core/tests")
    for root in ("core", "module", "flow", "tooling"):
        base = project_root / root
        if not base.exists():
            continue
        for directory in sorted(base.rglob("*")):
            if not directory.is_dir():
                continue
            rel = directory.relative_to(project_root)
            if any(part in skipped for part in rel.parts):
                continue
            name = rel.as_posix()
            if any(name == prefix or name.startswith(prefix + "/") for prefix in allowed_prefixes):
                continue
            if not (mirror_root / rel).exists():
                errors.append(f"rule scope missing for AGENTS.d/rules/workspace/project/{name}")
    # Every engineering directory must own a rule scope with at least one rule file.
    dir_skips = {"dist", "node_modules", "__pycache__", ".git", "data", "examples"}
    for directory in sorted(project_root.rglob("*")):
        if not directory.is_dir():
            continue
        rel = directory.relative_to(project_root)
        if any(part in dir_skips for part in rel.parts):
            continue
        scope_dir = mirror_root / rel
        if not scope_dir.is_dir():
            errors.append(f"rule scope missing for project/{rel.as_posix()}")
        elif not any(scope_dir.glob("*.md")):
            errors.append(f"rule scope has no rule file: AGENTS.d/rules/workspace/project/{rel.as_posix()}")
    # Every module node must own a rule scope with at least one rule file.
    for manifest in sorted(project_root.rglob("module.json")):
        rel = manifest.parent.relative_to(project_root)
        if any(part in skipped for part in rel.parts) or rel.parts[0] == "docs":
            continue
        scope_dir = mirror_root / rel
        if not scope_dir.is_dir():
            errors.append(f"node rule scope missing: AGENTS.d/rules/workspace/project/{rel.as_posix()}")
        elif not any(scope_dir.glob("*.md")):
            errors.append(f"node rule scope has no rule file: AGENTS.d/rules/workspace/project/{rel.as_posix()}")


def iter_doc_files() -> list[Path]:
    files = [WORKSPACE / "AGENTS.md"]
    for root, pattern in (("AGENTS.d", "*.md"), (".agents", "SKILL.md")):
        base = WORKSPACE / root
        if not base.exists():
            continue
        for path in sorted(base.rglob(pattern)):
            if any(part in DOC_SKIP_DIRS for part in path.relative_to(base).parts):
                continue
            files.append(path)
    return [path for path in files if path.exists()]


def resolve_doc_link(source: Path, target: str) -> Path | None:
    cleaned = target.strip().strip("<>").split("#", 1)[0].strip()
    if not cleaned:
        return None
    if re.match(r"^/[A-Za-z]:/", cleaned):
        cleaned = cleaned[1:]
    candidate = Path(cleaned)
    if candidate.is_absolute():
        return candidate
    return (source.parent / candidate).resolve()


def check_doc_links(errors: list[str], files: list[Path] | None = None) -> None:
    """Reject broken relative links under AGENTS.md and AGENTS.d.

    Skips AGENTS.d/raw (L3 evidence) and fenced code blocks, which hold counterexamples.
    """
    for path in files if files is not None else iter_doc_files():
        if not path.exists():
            continue
        try:
            rel = path.relative_to(WORKSPACE).as_posix()
        except ValueError:
            rel = str(path)
        in_fence = False
        for number, line in enumerate(path.read_text(encoding="utf-8").splitlines(), start=1):
            if DOC_FENCE.match(line):
                in_fence = not in_fence
                continue
            if in_fence:
                continue
            for match in DOC_LINK.finditer(line):
                target = match.group(1)
                if target.startswith(("http://", "https://", "mailto:", "#")):
                    continue
                resolved = resolve_doc_link(path, target)
                if resolved is not None and not resolved.exists():
                    errors.append(f"{rel}:{number}: broken link {target!r}")


DOC_SECTION = re.compile(r"^(#{2,3}) (\d+(?:\.\d+)?)", re.MULTILINE)
CODE_SPAN = re.compile(r"`([^`\n]+)`")
ROOT_PATH = re.compile(r"^(AGENTS\.d/|project/|\.agents/|AGENTS\.md$)")


def check_doc_refs(errors: list[str]) -> None:
    """Reject stale inline paths and unknown AGENTS.md section numbers in governance docs."""
    agents = (WORKSPACE / "AGENTS.md").read_text(encoding="utf-8")
    sections = {match.group(2) for match in DOC_SECTION.finditer(agents)}
    for path in iter_doc_files():
        rel = path.relative_to(WORKSPACE).as_posix()
        if path.parent == REQ_DIR and re.match(r"^\d{3}_", path.name):
            continue
        in_fence = False
        for number, line in enumerate(path.read_text(encoding="utf-8").splitlines(), start=1):
            if DOC_FENCE.match(line):
                in_fence = not in_fence
                continue
            if in_fence:
                continue
            for match in re.finditer(r"§(\d+(?:\.\d+)?)", line):
                if match.group(1) not in sections:
                    errors.append(f"{rel}:{number}: unknown AGENTS.md section §{match.group(1)}")
            for match in CODE_SPAN.finditer(line):
                token = match.group(1).strip()
                path = token.split()[0] if token else ""
                if not ROOT_PATH.match(path):
                    continue
                if any(char in path for char in "*<>{}|#") or "..." in path or "://" in path:
                    continue
                if path.startswith("outputs/") or "/.git" in path:
                    continue
                if not (WORKSPACE / path.rstrip("/")).exists():
                    errors.append(f"{rel}:{number}: missing inline path {path!r}")


STANDARD_SECTION = "## 标准需求卡"
TIMELINE_SECTION = "## 时间线"
REQUIRED_CARD_KEYS = (
    "background",
    "purpose",
    "goals",
    "non_goals",
    "hard_constraints",
    "acceptance",
    "execution_items",
    "rounds",
)
OPTIONAL_CARD_KEYS = ("rejected_options", "rule_impact", "read_decision", "plan", "open_questions")
ROUND_HEADING = re.compile(r"^### (R\d+) · (\d{4}-\d{2}-\d{2} \d{2}:\d{2}) · human$")
ROUND_PARTS = ("**原始表达（逐字）**", "**归纳**", "**AI 分析**")
SUMMARY_CATEGORIES = ("背景", "目的", "要求", "约束")
AI_KEYS = ("basis", "judgement", "impact", "open")
TODO_PLACEHOLDER = re.compile(r"(?:^|[\s（(])TODO(?:[：:]|\s*$)")


def section_lines(lines: list[str]) -> list[str]:
    return [line.strip() for line in lines if line.startswith("## ")]


def fenced_blocks(lines: list[str]) -> list[str]:
    """Return fenced code-block bodies, excluding the fence lines."""
    blocks: list[str] = []
    cursor = 0
    while cursor < len(lines):
        if lines[cursor].strip().startswith("```"):
            cursor += 1
            buffer: list[str] = []
            while cursor < len(lines) and not lines[cursor].strip().startswith("```"):
                buffer.append(lines[cursor])
                cursor += 1
            blocks.append("\n".join(buffer))
            cursor += 1
            continue
        cursor += 1
    return blocks


def no_duplicate_keys(pairs: list[tuple[str, object]]) -> dict[str, object]:
    result: dict[str, object] = {}
    for key, value in pairs:
        if key in result:
            raise ValueError(f"duplicate key {key!r}")
        result[key] = value
    return result


def has_todo(value: object) -> bool:
    """Detect placeholder TODO, not prose that merely mentions TODO."""
    if isinstance(value, str):
        return bool(TODO_PLACEHOLDER.search(value))
    if isinstance(value, list):
        return any(has_todo(entry) for entry in value)
    if isinstance(value, dict):
        return any(has_todo(key) or has_todo(entry) for key, entry in value.items())
    return False


def string_list(value: object, *, allow_empty: bool = False) -> bool:
    if not isinstance(value, list):
        return False
    if not allow_empty and not value:
        return False
    return all(isinstance(entry, str) and entry.strip() and not has_todo(entry) for entry in value)


def round_spans(lines: list[str]) -> list[dict[str, object]]:
    heads: list[tuple[int, str, str]] = []
    for index, line in enumerate(lines):
        match = ROUND_HEADING.match(line)
        if match:
            heads.append((index, match.group(1), match.group(2)))
    spans: list[dict[str, object]] = []
    for position, (start, rid, at) in enumerate(heads):
        if position + 1 < len(heads):
            end = heads[position + 1][0]
        else:
            end = next(
                (index for index in range(start + 1, len(lines)) if lines[index].strip() == STANDARD_SECTION),
                len(lines),
            )
        spans.append({"start": start, "end": end, "id": rid, "at": at})
    return spans


def check_original(path: Path, rid: str, lines: list[str], errors: list[str]) -> None:
    nonblank = [line for line in lines if line.strip()]
    if not nonblank:
        errors.append(f"{path.name}: round {rid} has empty original expression")
        return
    if any(not line.strip().startswith(">") for line in nonblank):
        errors.append(f"{path.name}: round {rid} original expression must use blockquote lines")
        return
    text = "\n".join(line.strip()[1:].strip() for line in nonblank)
    if not text.strip():
        errors.append(f"{path.name}: round {rid} original expression is empty")
    if has_todo(text):
        errors.append(f"{path.name}: round {rid} original expression still contains TODO")


def check_summary(path: Path, rid: str, lines: list[str], errors: list[str]) -> None:
    seen: set[str] = set()
    for line in lines:
        stripped = line.strip()
        if not stripped:
            continue
        match = re.match(r"^- (背景|目的|要求|约束)[：:]\s*(.*)$", stripped)
        if not match:
            errors.append(
                f"{path.name}: round {rid} summary line must start with 背景/目的/要求/约束: {stripped!r}"
            )
            continue
        category, content = match.group(1), match.group(2).strip()
        seen.add(category)
        if not content:
            errors.append(f"{path.name}: round {rid} summary '{category}' is empty")
        elif has_todo(content):
            errors.append(f"{path.name}: round {rid} summary '{category}' still contains TODO")
    for category in SUMMARY_CATEGORIES:
        if category not in seen:
            errors.append(f"{path.name}: round {rid} summary missing '{category}'")


def check_ai(path: Path, rid: str, lines: list[str], errors: list[str]) -> None:
    blocks = fenced_blocks(lines)
    if len(blocks) != 1:
        errors.append(
            f"{path.name}: round {rid} AI analysis must hold exactly one JSON block, found {len(blocks)}"
        )
        return
    try:
        data = json.loads(blocks[0], object_pairs_hook=no_duplicate_keys)
    except (json.JSONDecodeError, ValueError) as exc:
        errors.append(f"{path.name}: round {rid} AI analysis JSON invalid ({exc})")
        return
    if not isinstance(data, dict):
        errors.append(f"{path.name}: round {rid} AI analysis JSON must be an object")
        return
    if set(data) != set(AI_KEYS):
        errors.append(
            f"{path.name}: round {rid} AI analysis keys must be {', '.join(AI_KEYS)}"
        )
    for key in AI_KEYS:
        value = data.get(key)
        if not isinstance(value, list):
            errors.append(f"{path.name}: round {rid} AI analysis '{key}' must be a list")
            continue
        if key != "open" and not value:
            errors.append(f"{path.name}: round {rid} AI analysis '{key}' must not be empty")
        for entry in value:
            if not isinstance(entry, str) or not entry.strip():
                errors.append(f"{path.name}: round {rid} AI analysis '{key}' entries must be non-empty strings")
            elif has_todo(entry):
                errors.append(f"{path.name}: round {rid} AI analysis '{key}' still contains TODO")


def check_timeline(path: Path, lines: list[str], errors: list[str]) -> list[dict[str, str]]:
    """Rounds are append-only, verbatim, and carry exactly three ordered parts."""
    sections = section_lines(lines)
    for section in sections:
        if section not in {TIMELINE_SECTION, STANDARD_SECTION}:
            errors.append(f"{path.name}: section {section!r} is not allowed")
    if TIMELINE_SECTION not in sections:
        errors.append(f"{path.name}: missing '{TIMELINE_SECTION}'")
    spans = round_spans(lines)
    if not spans:
        errors.append(f"{path.name}: '{TIMELINE_SECTION}' needs at least one round heading")
        return []
    timeline: list[dict[str, str]] = []
    for expected, span in enumerate(spans, start=1):
        start = int(span["start"])
        end = int(span["end"])
        rid = str(span["id"])
        at = str(span["at"])
        if rid != f"R{expected}":
            errors.append(f"{path.name}: round {rid!r} must be R{expected}")
        try:
            datetime.strptime(at, "%Y-%m-%d %H:%M")
        except ValueError:
            errors.append(f"{path.name}: round {rid} invalid timestamp {at!r}; expected YYYY-MM-DD HH:MM")
        body = lines[start + 1:end]
        positions: list[int] = []
        for part in ROUND_PARTS:
            if part not in body:
                errors.append(f"{path.name}: round {rid} missing {part}")
                positions.append(-1)
            else:
                positions.append(body.index(part))
        if -1 in positions:
            continue
        if positions != sorted(positions) or len(set(positions)) != len(positions):
            errors.append(f"{path.name}: round {rid} parts must be 原始表达、归纳、AI 分析 in order")
            continue
        check_original(path, rid, body[positions[0] + 1:positions[1]], errors)
        check_summary(path, rid, body[positions[1] + 1:positions[2]], errors)
        check_ai(path, rid, body[positions[2] + 1:], errors)
        timeline.append({"id": rid, "at": at})
    return timeline


def check_rounds(path: Path, data: dict, timeline: list[dict[str, str]], errors: list[str]) -> None:
    rounds = data.get("rounds")
    if not isinstance(rounds, list) or not rounds:
        errors.append(f"{path.name}: standard card 'rounds' needs at least one round")
        return
    if len(rounds) != len(timeline):
        errors.append(
            f"{path.name}: standard card 'rounds' has {len(rounds)} entries but timeline has {len(timeline)}"
        )
    for index, item in enumerate(rounds):
        if not isinstance(item, dict):
            errors.append(f"{path.name}: standard card 'rounds' entries must be objects")
            continue
        for key in sorted(set(item) - {"id", "at", "actor", "summary"}):
            errors.append(f"{path.name}: standard card 'rounds' has unknown key '{key}'")
        for key in ("id", "at", "actor", "summary"):
            value = item.get(key)
            if not isinstance(value, str) or not value.strip():
                errors.append(f"{path.name}: standard card 'rounds' entry missing '{key}'")
            elif has_todo(value):
                errors.append(f"{path.name}: standard card 'rounds' entry '{key}' still contains TODO")
        if index < len(timeline):
            if item.get("id") != timeline[index]["id"]:
                errors.append(f"{path.name}: standard card round {index + 1} id does not match timeline")
            if item.get("at") != timeline[index]["at"]:
                errors.append(f"{path.name}: standard card round {index + 1} at does not match timeline")
        if item.get("actor") != "human":
            errors.append(f"{path.name}: standard card 'rounds' actor must be 'human'")


def parse_standard_card(
    path: Path, lines: list[str], errors: list[str], timeline: list[dict[str, str]]
) -> list[dict[str, str]]:
    """The single JSON block under the standard section is the only structured source."""
    if STANDARD_SECTION not in section_lines(lines):
        errors.append(f"{path.name}: missing '{STANDARD_SECTION}'")
        return []
    start = next(index for index, line in enumerate(lines) if line.strip() == STANDARD_SECTION)
    end = next((index for index in range(start + 1, len(lines)) if lines[index].startswith("## ")), len(lines))
    blocks = [block for block in fenced_blocks(lines[start + 1:end]) if block.strip()]
    if len(blocks) != 1:
        errors.append(f"{path.name}: '{STANDARD_SECTION}' must hold exactly one JSON block, found {len(blocks)}")
        return []
    try:
        data = json.loads(blocks[0], object_pairs_hook=no_duplicate_keys)
    except (json.JSONDecodeError, ValueError) as exc:
        errors.append(f"{path.name}: standard card JSON invalid ({exc})")
        return []
    if not isinstance(data, dict):
        errors.append(f"{path.name}: standard card JSON must be an object")
        return []
    for key in REQUIRED_CARD_KEYS:
        if key not in data:
            errors.append(f"{path.name}: standard card missing required key '{key}'")
    for key in sorted(set(data) - set(REQUIRED_CARD_KEYS) - set(OPTIONAL_CARD_KEYS)):
        errors.append(f"{path.name}: standard card has unknown key '{key}'")
    if has_todo(data):
        errors.append(f"{path.name}: standard card still contains TODO placeholders")
    for key in ("background", "purpose", "goals", "non_goals", "hard_constraints"):
        value = data.get(key)
        if not string_list(value):
            errors.append(f"{path.name}: standard card '{key}' must be a list of non-empty strings")
    acceptance = data.get("acceptance")
    if not string_list(acceptance):
        errors.append(f"{path.name}: standard card 'acceptance' needs at least one check")
    elif any("应该可以" in entry for entry in acceptance):
        errors.append(f"{path.name}: standard card 'acceptance' must not say 应该可以")
    check_rounds(path, data, timeline, errors)
    items = data.get("execution_items")
    if not isinstance(items, list):
        errors.append(f"{path.name}: standard card 'execution_items' must be a list")
        return []
    tasks: list[dict[str, str]] = []
    for item in items:
        if not isinstance(item, dict):
            errors.append(f"{path.name}: execution item must be an object")
            continue
        allowed = {"title", "owner", "status", "acceptance", "blocked_by", "unblock", "target", "hat", "action"}
        for key in sorted(set(item) - allowed):
            errors.append(f"{path.name}: execution item has unknown key '{key}'")
        title = str(item.get("title", "")).strip()
        owner = str(item.get("owner", "")).strip()
        state = str(item.get("status", "")).strip()
        check = str(item.get("acceptance", "")).strip()
        blocked_by = str(item.get("blocked_by", "")).strip()
        unblock = str(item.get("unblock", "")).strip()
        if not title:
            errors.append(f"{path.name}: execution item missing 'title'")
        if owner not in ROLES:
            errors.append(f"{path.name}: execution item {title!r} invalid owner {owner!r}")
        if state not in TASK_STATUS:
            errors.append(f"{path.name}: execution item {title!r} invalid status {state!r}")
        if not check:
            errors.append(f"{path.name}: execution item {title!r} missing 'acceptance'")
        if state == "blocked" and not TASK_REF.match(blocked_by):
            errors.append(f"{path.name}: execution item {title!r} blocked requires 3-digit 'blocked_by'")
        if unblock and unblock != "—" and not TASK_REF.match(unblock):
            errors.append(f"{path.name}: execution item {title!r} invalid 'unblock' {unblock!r}")
        target = str(item.get("target", "")).strip()
        if target and target not in TARGETS:
            errors.append(f"{path.name}: execution item {title!r} invalid 'target' {target!r}")
        hat = str(item.get("hat", "")).strip()
        if hat and hat not in ROLES:
            errors.append(f"{path.name}: execution item {title!r} invalid 'hat' {hat!r}")
        action = str(item.get("action", "")).strip()
        if action and not re.fullmatch(r"[a-z][a-z0-9_-]*", action):
            errors.append(f"{path.name}: execution item {title!r} invalid 'action' {action!r}")
        if has_todo(title) or has_todo(check):
            errors.append(f"{path.name}: execution item {title!r} still contains TODO")
        tasks.append(
            {
                "done": "x" if state == "done" else " ",
                "title": title,
                "owner": owner,
                "状态": state,
                "验收": check,
                "阻塞": blocked_by,
                "解除": unblock,
            }
        )
    rejected = data.get("rejected_options")
    if rejected is not None:
        if not isinstance(rejected, list):
            errors.append(f"{path.name}: standard card 'rejected_options' must be a list")
        else:
            for option in rejected:
                if not isinstance(option, dict):
                    errors.append(f"{path.name}: standard card 'rejected_options' entries must be objects")
                    continue
                for key in sorted(set(option) - {"option", "why_rejected"}):
                    errors.append(f"{path.name}: 'rejected_options' has unknown key '{key}'")
                for key in ("option", "why_rejected"):
                    value = option.get(key)
                    if not isinstance(value, str) or not value.strip():
                        errors.append(f"{path.name}: 'rejected_options' entry missing '{key}'")
                    elif has_todo(value):
                        errors.append(f"{path.name}: 'rejected_options' entry '{key}' still contains TODO")
    for key in ("rule_impact", "plan"):
        if key in data and not string_list(data.get(key)):
            errors.append(f"{path.name}: standard card '{key}' must be a non-empty list of strings")
    if "open_questions" in data and not string_list(data.get("open_questions"), allow_empty=True):
        errors.append(f"{path.name}: standard card 'open_questions' must be a list of strings")
    if "read_decision" in data:
        decision = data.get("read_decision")
        if not isinstance(decision, dict):
            errors.append(f"{path.name}: standard card 'read_decision' must be an object")
        else:
            for key in sorted(set(decision) - {"targets", "hats", "actions"}):
                errors.append(f"{path.name}: 'read_decision' has unknown key '{key}'")
            for key in ("targets", "hats", "actions"):
                if not string_list(decision.get(key)):
                    errors.append(f"{path.name}: 'read_decision.{key}' must be a non-empty list of strings")
            for target in decision.get("targets", []):
                if target not in TARGETS:
                    errors.append(f"{path.name}: 'read_decision.targets' invalid {target!r}")
            for hat in decision.get("hats", []):
                if hat not in ROLES:
                    errors.append(f"{path.name}: 'read_decision.hats' invalid {hat!r}")
            for action in decision.get("actions", []):
                if not re.fullmatch(r"[a-z][a-z0-9_-]*", action):
                    errors.append(f"{path.name}: 'read_decision.actions' invalid {action!r}")
    return tasks


def parse_legacy_tasks(path: Path, lines: list[str], errors: list[str]) -> list[dict[str, str]]:
    """Batch < B06 cards keep the markdown execution-item lines."""
    tasks: list[dict[str, str]] = []
    for line in lines:
        m = TASK.match(line)
        if not m:
            continue
        fields = {}
        for part in (m.group(3) or "").split("|"):
            if "=" in part:
                k, v = part.split("=", 1)
                fields[k.strip()] = v.strip()
        task = {"done": "x" if m.group(1) == "x" else " ", "title": m.group(2).strip()}
        task.update(fields)
        tasks.append(task)
        for key in ("owner", "状态", "验收"):
            if not task.get(key):
                errors.append(f"{path.name}: task '{task['title']}' missing '{key}='")
        if task.get("owner") and task["owner"] not in ROLES:
            errors.append(f"{path.name}: task '{task['title']}' invalid owner '{task['owner']}'")
        state = task.get("状态")
        if state and state not in TASK_STATUS:
            errors.append(f"{path.name}: task '{task['title']}' invalid status '{state}'")
        if task["done"] == "x" and state != "done":
            errors.append(f"{path.name}: task '{task['title']}' checked but status is '{state}'")
        if task["done"] == " " and state == "done":
            errors.append(f"{path.name}: task '{task['title']}' unchecked but status is 'done'")
        blocked_by = task.get("阻塞")
        unblock = task.get("解除")
        if state == "blocked":
            if not blocked_by:
                errors.append(f"{path.name}: task '{task['title']}' status blocked requires '阻塞='")
            elif not TASK_REF.match(blocked_by):
                errors.append(f"{path.name}: task '{task['title']}' invalid '阻塞=' {blocked_by!r}")
        if unblock and unblock != "—" and not TASK_REF.match(unblock):
            errors.append(f"{path.name}: task '{task['title']}' invalid '解除=' {unblock!r}")
    return tasks

def parse_card(path: Path) -> tuple[dict[str, str], list[dict[str, str]], list[str]]:
    errors: list[str] = []
    meta: dict[str, str] = {}
    tasks: list[dict[str, str]] = []
    text = path.read_text(encoding="utf-8")
    lines = text.splitlines()
    if not lines or lines[0].strip() != "<!--":
        return meta, tasks, [f"{path.name}: missing front matter"]
    for line in lines[1:]:
        if line.strip() == "-->":
            break
        m = HEADER.match(line.strip())
        if m:
            meta[m.group(1)] = m.group(2).strip()
    for key in ("status", "owner", "batch", "labels", "priority", "updated", "source"):
        if not meta.get(key):
            errors.append(f"{path.name}: front matter missing '{key}'")
    if meta.get("status") and meta["status"] not in STATUS:
        errors.append(f"{path.name}: invalid status '{meta['status']}'")
    if meta.get("priority") and meta["priority"] not in PRIORITY:
        errors.append(f"{path.name}: invalid priority '{meta['priority']}'")
    targets = split_list(meta.get("targets", ""))
    if not targets:
        errors.append(f"{path.name}: front matter missing 'targets'")
    for target in targets:
        if target not in TARGETS:
            errors.append(f"{path.name}: invalid target {target!r}; expected agent|project|workspace")
    for hat in split_list(meta.get("hats", "")):
        if hat not in ROLES:
            errors.append(f"{path.name}: invalid hat {hat!r}; expected lead|dev|review|release|human")
    for action in split_list(meta.get("actions", "")):
        if not re.fullmatch(r"[a-z][a-z0-9_-]*", action):
            errors.append(f"{path.name}: invalid action {action!r}; expected a lowercase token")
    hold = meta.get("hold", "").strip()
    if hold and hold != "—" and meta.get("status") not in {"accepted", "doing"}:
        errors.append(
            f"{path.name}: 'hold' only allowed on accepted/doing cards, not '{meta.get('status')}'"
        )
    if meta.get("updated"):
        value = meta["updated"]
        try:
            if not ISO_DATE.match(value):
                raise ValueError
            date.fromisoformat(value)
        except ValueError:
            errors.append(f"{path.name}: invalid 'updated' {value!r}; expected YYYY-MM-DD")
    batch = meta.get("batch", "")
    if batch and not BATCH.match(batch):
        errors.append(f"{path.name}: invalid 'batch' {batch!r}; expected BNN")
    if batch_is_constrained(batch):
        for key in ("depends", "scope"):
            if not meta.get(key):
                errors.append(f"{path.name}: front matter missing '{key}' (required for {batch})")
        for dep in split_list(meta.get("depends", "")):
            if not TASK_REF.match(dep):
                errors.append(f"{path.name}: invalid 'depends' token {dep!r}; expected a 3-digit requirement id")
            elif dep == path.name[:3]:
                errors.append(f"{path.name}: 'depends' must not reference the card itself")
        scope_tokens = split_list(meta.get("scope", ""))
        if not scope_tokens:
            errors.append(f"{path.name}: 'scope' must list at least one path")
        for token in scope_tokens:
            if token in {"全部", "all", "*", "**"}:
                errors.append(f"{path.name}: 'scope' must not use wildcard {token!r}")
    standard = STANDARD_SECTION in section_lines(lines) or (
        batch_is_constrained(batch) and path.parent == REQ_DIR
    )
    if standard:
        timeline = check_timeline(path, lines, errors)
        tasks = parse_standard_card(path, lines, errors, timeline)
    else:
        tasks = parse_legacy_tasks(path, lines, errors)
    status = meta.get("status")
    if status in {"accepted", "doing"} and not tasks:
        errors.append(f"{path.name}: status '{status}' requires at least one execution item")
    if status == "doing" and not any(task.get("状态") == "doing" for task in tasks):
        errors.append(f"{path.name}: status doing requires an execution item with status=doing")
    if status == "dropped" and tasks:
        errors.append(f"{path.name}: status 'dropped' cannot carry execution items")
    if status == "done" and any(task["done"] == " " for task in tasks):
        errors.append(f"{path.name}: status done but has open execution items")
    return meta, tasks, errors


def batch_is_constrained(batch: str) -> bool:
    """B06 and later are session groups that carry landing and ordering rules."""
    if not BATCH.match(batch or ""):
        return False
    return int(batch[1:]) >= CONSTRAINED_MIN


def group_state(statuses: list[str]) -> str:
    """ready / landing / landed, derived from member card statuses."""
    unique = {status for status in statuses if status}
    if "doing" in unique:
        return "landing"
    if unique and unique <= {"done", "dropped"}:
        return "landed"
    return "ready"


def scopes_conflict(left: list[str], right: list[str]) -> list[str]:
    """Paths two cards would both touch: same path, nested path, or a shared hot file."""
    conflicts: set[str] = set()
    for first in left:
        for second in right:
            if first == second:
                conflicts.add(first)
                continue
            first_dir = first.rstrip("/")
            second_dir = second.rstrip("/")
            if second_dir.startswith(first_dir + "/") or first_dir.startswith(second_dir + "/"):
                conflicts.add(first if len(first) <= len(second) else second)
                continue
            name = Path(first).name
            if name.lower() == Path(second).name.lower() and name.lower() in HOT_FILES:
                conflicts.add(name)
    return sorted(conflicts)


def plan_waves(entries: list[dict]) -> list[dict]:
    """Topologically order cards into waves; one wave holds cards whose scopes do not conflict."""
    remaining = [dict(entry) for entry in entries]
    placed: set[str] = set()
    waves: list[dict] = []
    blocked_reason: dict[str, str] = {}
    while remaining:
        ready = [entry for entry in remaining if set(entry.get("depends", [])) <= placed]
        if not ready:
            break
        wave: list[dict] = []
        for entry in sorted(ready, key=lambda item: item["id"]):
            conflict = ""
            for chosen in wave:
                found = scopes_conflict(entry.get("scope", []), chosen.get("scope", []))
                if found:
                    conflict = f"与 {chosen['id']} 共享 {found[0]}"
                    break
            if conflict:
                blocked_reason[entry["id"]] = conflict
                continue
            wave.append(entry)
        if not wave:
            wave = [ready[0]]
        members = []
        for entry in wave:
            depends = sorted(set(entry.get("depends", [])))
            reason = blocked_reason.pop(entry["id"], "") or (f"依赖 {','.join(depends)}" if depends else "无依赖")
            members.append({"id": entry["id"], "reason": reason})
            placed.add(entry["id"])
        remaining = [entry for entry in remaining if entry["id"] not in placed]
        waves.append({"cards": members})
    return waves


def group_entries(cards) -> dict[str, list[dict]]:
    groups: dict[str, list[dict]] = {}
    for rid, meta, tasks in cards:
        groups.setdefault(meta.get("batch", "?"), []).append(
            {
                "id": rid,
                "status": meta.get("status", ""),
                "depends": split_list(meta.get("depends", "")),
                "scope": split_list(meta.get("scope", "")),
                "hold": meta.get("hold", "").strip(),
                "open": sum(1 for task in tasks if task["done"] == " "),
            }
        )
    for members in groups.values():
        members.sort(key=lambda item: item["id"])
    return groups


def build_target_section(cards) -> list[str]:
    groups: dict[str, list[str]] = {}
    for rid, meta, _tasks in cards:
        targets = split_list(meta.get("targets", ""))
        primary = targets[0] if targets else "—"
        groups.setdefault(primary, []).append(rid)
    lines = [
        "## 维度",
        "",
        "按主 target 分组；多 target 卡见主表。",
        "",
        "| 维度 | 卡 |",
        "|---|---|",
    ]
    order = ["agent", "project", "workspace"]
    for target in order + sorted(set(groups) - set(order)):
        if target in groups:
            lines.append(f"| {target} | {','.join(groups[target])} |")
    return lines


def build_group_section(cards) -> list[str]:
    groups = group_entries(cards)
    lines = [
        "## 分组",
        "",
        "批次语义见 AGENTS.d/rules/workspace/requirement/batch.md 的「批次与分组」；本节由需求卡生成。",
        "",
        "| 组 | 状态 | legacy | 卡 | 下一张可执行 | 挂起 |",
        "|---|---|---|---|---|---|",
    ]
    for batch in sorted(groups):
        members = groups[batch]
        state = group_state([entry["status"] for entry in members])
        legacy = "是" if batch in LEGACY_BATCHES else "否"
        ids = ",".join(entry["id"] for entry in members)
        held = [entry["id"] for entry in members if entry.get("hold") and entry["hold"] != "—"]
        next_card = "—"
        for wave in plan_waves(members):
            for member in wave["cards"]:
                entry = next(item for item in members if item["id"] == member["id"])
                if entry["status"] in {"accepted", "doing"} and not (
                    entry.get("hold") and entry["hold"] != "—"
                ):
                    next_card = entry["id"]
                    break
            if next_card != "—":
                break
        hold_cell = ",".join(held) or "—"
        lines.append(f"| {batch} | {state} | {legacy} | {ids} | {next_card} | {hold_cell} |")
    return lines


def build_index(cards: list[tuple[str, dict[str, str], list[dict[str, str]]]]) -> str:
    rows = []
    for rid, meta, tasks in cards:
        done = sum(1 for t in tasks if t["done"] == "x")
        progress = f"{done}/{len(tasks)}" if tasks else "—"
        title = meta.get("title", "")
        targets = ", ".join(split_list(meta.get("targets", "")))
        hold = meta.get("hold", "").strip() or "—"
        rows.append(
            f"| {rid} | [{title}]({meta['file']}) | {meta['status']} | {meta['owner']} | "
            f"{meta['priority']} | {meta['batch']} | {targets} | {meta['labels']} | {progress} | {hold} |"
        )
    head = [
        "<!--",
        "generated: core/internal/build/check/consistency.py --write",
        "do not edit: 修改需求请改 NNN_*.md 后重跑 consistency.py --write",
        "-->",
        "# 需求清单",
        "",
        "由需求卡生成，勿手工编辑。状态与执行项以卡为准。",
        "",
        "| ID | 需求 | 状态 | owner | 优先级 | 批次 | 维度 | 标签 | 执行项 | 挂起 |",
        "|---|---|---|---|---|---|---|---|---|---|",
        *rows,
        "",
        *build_target_section(cards),
        "",
        *build_group_section(cards),
        "",
        "## 口径",
        "",
        "- 状态：`accepted` 建卡即确认，`doing` 实施中，`done` 完成，`dropped` 废弃。",
        "- `hold` 标记暂缓卡；挂起卡不计入「下一张可执行」，恢复时清 `hold`。",
        "- 执行项写在 `## 标准需求卡` 的 `execution_items`；`batch<B06` 旧卡按卡内 `- [ ]` 行解析。",
        "- 需求 `done` 要求全部执行项勾选。",
    ]
    return "\n".join(head)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--write", action="store_true", help="regenerate the index")
    args = parser.parse_args()

    errors: list[str] = []
    check_doc_links(errors)
    check_doc_refs(errors)
    check_rules(errors)
    check_project_mirror(errors)
    cards: list[tuple[str, dict[str, str], list[dict[str, str]]]] = []
    active_cards: list[tuple[str, dict[str, str], list[dict[str, str]]]] = []
    for path in iter_cards():
        m = CARD.match(path.name)
        if not m:
            errors.append(f"{path.name}: file name must be NNN_topic.md")
            continue
        meta, tasks, card_errors = parse_card(path)
        errors.extend(card_errors)
        meta["file"] = path.name
        if not meta.get("title"):
            for line in path.read_text(encoding="utf-8").splitlines():
                if line.startswith("# "):
                    meta["title"] = line[2:].strip()
                    break
        entry = (m.group(1), meta, tasks)
        cards.append(entry)
        if path.parent == REQ_DIR:
            active_cards.append(entry)

    cards_by_id = {rid: (meta, tasks) for rid, meta, tasks in cards}
    open_by_rid = {rid: [t for t in tasks if t["done"] == " "] for rid, _meta, tasks in cards}
    for rid, _meta, tasks in cards:
        for task in tasks:
            for field in ("阻塞", "解除"):
                ref = task.get(field)
                if ref and ref != "—" and TASK_REF.match(ref) and ref not in cards_by_id:
                    errors.append(f"{rid}: task '{task['title']}' {field}={ref} references unknown requirement")

    groups = group_entries(active_cards)
    for batch, members in groups.items():
        if not BATCH.match(batch):
            errors.append(f"batch {batch!r}: invalid batch id; expected BNN")
            continue
        for entry in members:
            for dep in entry["depends"]:
                if dep not in cards_by_id:
                    errors.append(f"{entry['id']}: 'depends' references unknown requirement {dep}")
                elif cards_by_id[dep][0].get("batch") != batch:
                    other = cards_by_id[dep][0].get("batch")
                    errors.append(f"{entry['id']}: cross-group dependency {dep} ({other} != {batch})")
        placed = sum(len(wave["cards"]) for wave in plan_waves(members))
        if placed != len(members):
            errors.append(f"batch {batch}: dependency cycle")
    landing = sorted(
        batch
        for batch, members in groups.items()
        if batch_is_constrained(batch) and group_state([entry["status"] for entry in members]) == "landing"
    )
    if len(landing) > 1:
        errors.append("multiple constrained groups in landing: " + ", ".join(landing))

    for rid, meta, _tasks in cards:
        design = meta.get("design", "").strip()
        if design and design != "—":
            target = design_path(design)
            if not target.exists():
                errors.append(f"{rid}: design file missing: {design}")
            else:
                state = read_rule_meta(target).get("status", "")
                if state != "active":
                    errors.append(f"{rid}: design {design} is '{state or 'missing'}' (needs active)")

    ids = [rid for rid, _, _ in cards]
    if len(set(ids)) != len(ids):
        errors.append("duplicate requirement id")

    expected = build_index(active_cards)
    if args.write:
        INDEX.write_text(expected + "\n", encoding="utf-8", newline="\n")
    elif not INDEX.exists():
        errors.append("requirements/index.md missing; run consistency.py --write")
    elif INDEX.read_text(encoding="utf-8").rstrip() != expected.rstrip():
        errors.append("requirements/index.md is stale; run consistency.py --write")

    for message in errors:
        print(f"ERROR {message}")
    open_tasks = sum(len(items) for items in open_by_rid.values())
    design_refs = {
        meta.get("design", "").strip()
        for _rid, meta, _tasks in active_cards
        if meta.get("design", "").strip() not in {"", "—"}
    }
    if errors:
        print(f"FAILED requirements={len(active_cards)}")
        return 1

    print(
        f"OK requirements={len(active_cards)} archived={len(cards) - len(active_cards)} "
        f"designs={len(design_refs)} open_tasks={open_tasks}"
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())
