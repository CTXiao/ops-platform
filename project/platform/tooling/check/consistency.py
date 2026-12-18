#!/usr/bin/env python3
"""Validate requirement cards and keep the generated index in sync."""

from __future__ import annotations

import argparse
import re
import sys
from datetime import date
from pathlib import Path

WORKSPACE = Path(__file__).resolve().parents[4]
REQ_DIR = WORKSPACE / "AGENTS.d/project/platform/requirement"
INDEX = REQ_DIR / "index.md"
PLATFORM_DOCS = WORKSPACE / "AGENTS.d/project/platform"
DECISION = PLATFORM_DOCS / "decision.md"
DESIGN_DIR = PLATFORM_DOCS / "design"

STATUS = {"proposed", "accepted", "doing", "done", "dropped"}
PRIORITY = {"p0", "p1", "p2"}
TASK_STATUS = {"open", "doing", "blocked", "done"}
ROLES = {"lead", "dev", "review", "release", "human"}
DECISION_STATUS = {"landed", "pending", "superseded", "withdrawn"}
DESIGN_STATUS = {"draft", "active", "superseded", "archived"}
TASK = re.compile(r"^- \[( |x)\] (.+?)(?:\s*\|\s*(.*))?$")
CARD = re.compile(r"^(\d{3})_[a-z0-9]+\.md$")
ISO_DATE = re.compile(r"^\d{4}-\d{2}-\d{2}$")
TASK_REF = re.compile(r"^\d{3}$")
HEADER = re.compile(r"^(status|owner|batch|labels|priority|updated|source|decisions|design): (.*)$")
DECISION_ROW = re.compile(
    r"^\| (D\d{4}) \| (\d{4}-\d{2}-\d{2}) \| (.*?) \| (.*?) \| (.*?) \| (.*?) "
    r"\| (landed|pending|superseded|withdrawn) \| (.*?) \| (.*?) \|$"
)
DESIGN_HEADER = re.compile(r"^(status|owner|updated|scope|requirements|superseded_by): (.*)$")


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
        did, day, _title, _why, _rejected, landing, status, source, note = m.groups()
        if did in rows:
            errors.append(f"decision.md: duplicate {did}")
        try:
            date.fromisoformat(day)
        except ValueError:
            errors.append(f"decision {did}: invalid date {day}")
        if status not in DECISION_STATUS:
            errors.append(f"decision {did}: invalid status {status}")
        rows[did] = {
            "date": day,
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
    if meta.get("updated"):
        value = meta["updated"]
        try:
            if not ISO_DATE.match(value):
                raise ValueError
            date.fromisoformat(value)
        except ValueError:
            errors.append(f"{path.name}: invalid 'updated' {value!r}; expected YYYY-MM-DD")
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


def build_index(cards: list[tuple[str, dict[str, str], list[dict[str, str]]]]) -> str:
    rows = []
    for rid, meta, tasks in cards:
        done = sum(1 for t in tasks if t["done"] == "x")
        progress = f"{done}/{len(tasks)}" if tasks else "—"
        title = meta.get("title", "")
        rows.append(
            f"| {rid} | [{title}]({meta['file']}) | {meta['status']} | {meta['owner']} | "
            f"{meta['priority']} | {meta['batch']} | {meta['labels']} | {progress} |"
        )
    head = [
        "<!--",
        "generated: tooling/check/consistency.py --write",
        "do not edit: 修改需求请改 NNN_*.md 后重跑 make index",
        "-->",
        "# 需求清单",
        "",
        "由需求卡生成，勿手工编辑。状态与执行项以卡为准。",
        "",
        "| ID | 需求 | 状态 | owner | 优先级 | 批次 | 标签 | 执行项 |",
        "|---|---|---|---|---|---|---|---|",
        *rows,
        "",
        "## 口径",
        "",
        "- 状态：`proposed` 待确认，`accepted` 已确认，`doing` 实施中，`done` 完成，`dropped` 废弃。",
        "- 执行项写在卡内 `## 执行项`，格式 `- [ ] 标题 | owner=… | 状态=open|doing|blocked | 验收=…`。",
        "- 需求 `done` 要求全部执行项勾选。",
    ]
    return "\n".join(head)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--write", action="store_true", help="regenerate the index")
    args = parser.parse_args()

    errors: list[str] = []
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
    for rid, meta, _tasks in cards:
        for did in split_list(meta.get("decisions", "")):
            if did not in decision_rows:
                errors.append(f"{rid}: references unknown decision {did}")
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
                if not any((base / loc).exists() for base in (WORKSPACE, WORKSPACE / "project/platform")):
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
        errors.append("requirement/index.md missing; run make index")
    elif INDEX.read_text(encoding="utf-8").rstrip() != expected.rstrip():
        errors.append("requirement/index.md is stale; run make index")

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
