#!/usr/bin/env python3
"""Validate requirement cards and keep the generated index in sync."""

from __future__ import annotations

import argparse
import re
import sys
from datetime import date
from pathlib import Path

WORKSPACE = Path(__file__).resolve().parents[3]
REQ_DIR = WORKSPACE / "AGENTS.d/requirements"
INDEX = REQ_DIR / "index.md"
PLATFORM_DOCS = WORKSPACE / "AGENTS.d/project"
DECISION = WORKSPACE / "AGENTS.d/decisions/decision.md"
DESIGN_DIR = PLATFORM_DOCS / "design"

STATUS = {"proposed", "accepted", "doing", "done", "dropped"}
PRIORITY = {"p0", "p1", "p2"}
TASK_STATUS = {"open", "doing", "blocked", "done"}
ROLES = {"lead", "dev", "review", "release", "human"}
TARGETS = {"agent", "project", "workspace"}
DECISION_STATUS = {"landed", "pending", "superseded", "withdrawn"}
DESIGN_STATUS = {"draft", "active", "superseded", "archived"}
TASK = re.compile(r"^- \[( |x)\] (.+?)(?:\s*\|\s*(.*))?$")
CARD = re.compile(r"^(\d{3})_[a-z0-9]+\.md$")
ISO_DATE = re.compile(r"^\d{4}-\d{2}-\d{2}$")
TASK_REF = re.compile(r"^\d{3}$")
HEADER = re.compile(
    r"^(status|owner|batch|labels|priority|updated|targets|hold|depends|scope|source|decisions|design): (.*)$"
)
DECISION_ROW = re.compile(
    r"^\| (D\d{4}) \| (\d{4}-\d{2}-\d{2}) \| (.*?) \| (.*?) \| (.*?) \| (.*?) \| (.*?) "
    r"\| (landed|pending|superseded|withdrawn) \| (.*?) \| (.*?) \|$"
)
DESIGN_HEADER = re.compile(r"^(status|owner|updated|scope|requirements|superseded_by): (.*)$")
BATCH = re.compile(r"^B\d{2}$")
LEGACY_BATCHES = {"B00", "B01", "B02", "B03", "B04", "B05"}
CONSTRAINED_MIN = 6
HOT_FILES = {"index.md", "makefile", "execution.md", "requirement.md", "check.ps1"}
DOC_LINK = re.compile(r"\[[^\]]*\]\(([^)\s]+)(?:\s+\"[^\"]*\")?\)")
DOC_FENCE = re.compile(r"^\s*(`{3}|~~~)")
RETIRED_DOC = re.compile(r"(?<![\w/])docs/[A-Za-z0-9_./-]+")
DOC_SKIP_DIRS = {"raw", "archive"}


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


def parse_decisions(errors: list[str]) -> dict[str, dict[str, str]]:
    rows: dict[str, dict[str, str]] = {}
    if not DECISION.exists():
        errors.append("decision.md missing")
        return rows
    for line in DECISION.read_text(encoding="utf-8").splitlines():
        m = DECISION_ROW.match(line)
        if not m:
            if line.startswith("| D"):
                errors.append(f"decision.md: malformed row: {line[:100]}")
            continue
        did, day, target, _title, _why, _rejected, landing, status, source, note = m.groups()
        if did in rows:
            errors.append(f"decision.md: duplicate {did}")
        try:
            date.fromisoformat(day)
        except ValueError:
            errors.append(f"decision {did}: invalid date {day}")
        if status not in DECISION_STATUS:
            errors.append(f"decision {did}: invalid status {status}")
        targets = split_list(target)
        if not targets:
            errors.append(f"decision {did}: missing target")
        for item in targets:
            if item not in TARGETS:
                errors.append(f"decision {did}: invalid target {item!r}; expected agent|project|workspace")
        rows[did] = {
            "date": day,
            "target": target.strip(),
            "landing": landing,
            "status": status,
            "source": source.strip(),
            "note": note.strip(),
        }
    return rows


def parse_designs(errors: list[str]) -> dict[str, set[str]]:
    docs: dict[str, set[str]] = {}
    scopes: dict[str, str] = {}
    if not DESIGN_DIR.exists():
        return docs
    for path in sorted(DESIGN_DIR.glob("*.md")):
        rel = path.relative_to(PLATFORM_DOCS).as_posix()
        meta: dict[str, str] = {}
        lines = path.read_text(encoding="utf-8").splitlines()
        if not lines or lines[0].strip() != "<!--":
            errors.append(f"{rel}: missing front matter")
            continue
        for line in lines[1:]:
            if line.strip() == "-->":
                break
            m = DESIGN_HEADER.match(line.strip())
            if m:
                meta[m.group(1)] = m.group(2).strip()
        for key in ("status", "owner", "updated", "scope", "requirements"):
            if not meta.get(key):
                errors.append(f"{rel}: front matter missing '{key}'")
        if meta.get("status") and meta["status"] not in DESIGN_STATUS:
            errors.append(f"{rel}: invalid status '{meta['status']}'")
        scope = meta.get("scope", "")
        if meta.get("status") == "active":
            if scope in scopes:
                errors.append(f"{rel}: duplicate active design scope '{scope}' (also {scopes[scope]})")
            elif scope:
                scopes[scope] = rel
        if meta.get("status") == "superseded" and not meta.get("superseded_by"):
            errors.append(f"{rel}: superseded design requires superseded_by")
        docs[rel] = set(split_list(meta.get("requirements", "")))
    return docs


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
    """Reject broken relative links and retired docs/ paths under AGENTS.md and AGENTS.d.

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
            for match in RETIRED_DOC.finditer(line):
                token = match.group(0).rstrip(".,;:)]")
                if token in {"docs", "docs/"}:
                    continue
                errors.append(f"{rel}:{number}: retired path {token!r}; docs/ was removed")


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
        if rel == "AGENTS.d/decisions/decision.md":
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
    hold = meta.get("hold", "").strip()
    if hold and hold != "—":
        if not re.fullmatch(r"D\d{4}", hold):
            errors.append(f"{path.name}: invalid 'hold' {hold!r}; expected DNNNN or —")
        elif meta.get("status") not in {"accepted", "doing"}:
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
                errors.append(f"{path.name}: task '{task['title']}' invalid '阻塞=' {blocked_by!r}; expected a 3-digit requirement id")
        if unblock and unblock != "—" and not TASK_REF.match(unblock):
            errors.append(f"{path.name}: task '{task['title']}' invalid '解除=' {unblock!r}; expected a 3-digit requirement id or —")
    if meta.get("status") in {"proposed", "dropped"} and tasks:
        errors.append(f"{path.name}: status '{meta['status']}' cannot carry execution items")
    if meta.get("status") == "done" and any(t["done"] == " " for t in tasks):
        errors.append(f"{path.name}: status done but has open execution items")
    if meta.get("status") == "doing" and not any(t["done"] == " " for t in tasks):
        errors.append(f"{path.name}: status doing but no open execution items")
    return meta, tasks, errors


def batch_is_constrained(batch: str) -> bool:
    """B06 and later are session groups that carry landing and ordering rules."""
    if not BATCH.match(batch or ""):
        return False
    return int(batch[1:]) >= CONSTRAINED_MIN


def group_state(statuses: list[str]) -> str:
    """planning / ready / landing / landed, derived from member card statuses."""
    unique = {status for status in statuses if status}
    if "doing" in unique:
        return "landing"
    if unique and unique <= {"done", "dropped"}:
        return "landed"
    if "accepted" in unique:
        return "ready"
    return "planning"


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
        "批次语义见 AGENTS.d/requirements/method.md 的「分组」；本节由需求卡生成。",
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
        "generated: tooling/check/consistency.py --write",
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
        "- 状态：`proposed` 待确认，`accepted` 已确认，`doing` 实施中，`done` 完成，`dropped` 废弃。",
        "- `hold` 标记暂缓卡；挂起卡不计入「下一张可执行」，恢复时清 `hold`。",
        "- 执行项写在卡内 `## 执行项`，格式 `- [ ] 标题 | owner=… | 状态=open|doing|blocked | 验收=…`。",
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
    cards: list[tuple[str, dict[str, str], list[dict[str, str]]]] = []
    for path in sorted(REQ_DIR.glob("[0-9][0-9][0-9]_*.md")):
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
        cards.append((m.group(1), meta, tasks))

    if not cards:
        print("error: no requirement cards found")
        return 1

    cards_by_id = {rid: (meta, tasks) for rid, meta, tasks in cards}
    open_by_rid = {rid: [t for t in tasks if t["done"] == " "] for rid, _meta, tasks in cards}
    for rid, _meta, tasks in cards:
        for task in tasks:
            for field in ("阻塞", "解除"):
                ref = task.get(field)
                if ref and ref != "—" and TASK_REF.match(ref) and ref not in cards_by_id:
                    errors.append(f"{rid}: task '{task['title']}' {field}={ref} references unknown requirement")

    decision_rows = parse_decisions(errors)
    design_docs = parse_designs(errors)
    for rel, requirements in design_docs.items():
        for rid in requirements:
            if rid not in cards_by_id:
                errors.append(f"{rel}: references unknown requirement {rid}")
    groups = group_entries(cards)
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
        for did in split_list(meta.get("decisions", "")):
            if did not in decision_rows:
                errors.append(f"{rid}: references unknown decision {did}")
        hold = meta.get("hold", "").strip()
        if hold and hold != "—":
            row = decision_rows.get(hold)
            if row is None:
                errors.append(f"{rid}: hold references unknown decision {hold}")
            elif row["status"] in {"superseded", "withdrawn"}:
                errors.append(f"{rid}: hold decision {hold} is {row['status']}")
        design = meta.get("design", "").strip()
        if design and design != "—":
            target = PLATFORM_DOCS / design
            if not target.exists():
                errors.append(f"{rid}: design file missing: {design}")
            elif rid not in design_docs.get(design, set()):
                errors.append(f"{rid}: design {design} does not list requirement {rid}")

    for did, row in decision_rows.items():
        source_ids = split_list(row["source"])
        if not source_ids:
            errors.append(f"decision {did}: source requirement required")
        for sid in source_ids:
            if not re.fullmatch(r"\d{3}", sid):
                errors.append(f"decision {did}: source '{sid}' must be a 3-digit requirement id")
            elif sid not in cards_by_id:
                errors.append(f"decision {did}: source requirement {sid} not found")
        if row["status"] == "landed":
            for loc in split_list(row["landing"]):
                if not any((base / loc).exists() for base in (WORKSPACE, WORKSPACE / "project")):
                    errors.append(f"decision {did}: landing path missing: {loc}")
        if row["status"] == "pending":
            if not any(open_by_rid.get(sid) for sid in source_ids if sid in open_by_rid):
                errors.append(f"decision {did}: pending but source requirement has no open execution item")
        if row["status"] == "withdrawn" and not row["note"].strip():
            errors.append(f"decision {did}: withdrawn requires a note/reason")

    ids = [rid for rid, _, _ in cards]
    if len(set(ids)) != len(ids):
        errors.append("duplicate requirement id")

    expected = build_index(cards)
    if args.write:
        INDEX.write_text(expected + "\n", encoding="utf-8", newline="\n")
    elif not INDEX.exists():
        errors.append("requirements/index.md missing; run consistency.py --write")
    elif INDEX.read_text(encoding="utf-8").rstrip() != expected.rstrip():
        errors.append("requirements/index.md is stale; run consistency.py --write")

    for message in errors:
        print(f"ERROR {message}")
    open_tasks = sum(len(items) for items in open_by_rid.values())
    if errors:
        print(f"FAILED requirements={len(cards)}")
        return 1

    print(f"OK requirements={len(cards)} decisions={len(decision_rows)} designs={len(design_docs)} open_tasks={open_tasks}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
