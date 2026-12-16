#!/usr/bin/env python3
"""Validate requirement cards and keep the generated index in sync."""

from __future__ import annotations

import argparse
import re
import sys
from pathlib import Path

WORKSPACE = Path(__file__).resolve().parents[4]
REQ_DIR = WORKSPACE / "AGENTS.d/project/platform/requirement"
INDEX = REQ_DIR / "index.md"

STATUS = {"proposed", "accepted", "doing", "done", "dropped"}
PRIORITY = {"p0", "p1", "p2"}
TASK = re.compile(r"^- \[( |x)\] (.+?)(?:\s*\|\s*(.*))?$")
CARD = re.compile(r"^(\d{3})_[a-z0-9]+\.md$")
HEADER = re.compile(r"^(status|owner|batch|labels|priority|source): (.*)$")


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
    for key in ("status", "owner", "batch", "labels", "priority", "source"):
        if not meta.get(key):
            errors.append(f"{path.name}: front matter missing '{key}'")
    if meta.get("status") and meta["status"] not in STATUS:
        errors.append(f"{path.name}: invalid status '{meta['status']}'")
    if meta.get("priority") and meta["priority"] not in PRIORITY:
        errors.append(f"{path.name}: invalid priority '{meta['priority']}'")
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
    if meta.get("status") in {"proposed", "dropped"} and tasks:
        errors.append(f"{path.name}: status '{meta['status']}' cannot carry execution items")
    if meta.get("status") == "done" and any(t["done"] == " " for t in tasks):
        errors.append(f"{path.name}: status done but has open execution items")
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
    if errors:
        print(f"FAILED requirements={len(cards)}")
        return 1
    open_tasks = sum(1 for _, _, tasks in cards for t in tasks if t["done"] == " ")
    print(f"OK requirements={len(cards)} open_tasks={open_tasks}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
