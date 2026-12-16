#!/usr/bin/env python3
"""Check that requirement index, requirement cards and backlog agree."""

from __future__ import annotations

import re
import sys
from pathlib import Path

PLATFORM = Path(__file__).resolve().parents[2]
WORKSPACE = PLATFORM.parents[1]
REQ_DIR = WORKSPACE / "AGENTS.d/project/platform/requirement"
INDEX = REQ_DIR / "index.md"
BACKLOG = WORKSPACE / "AGENTS.d/project/platform/status/backlog.md"

STATUS = {"proposed", "accepted", "doing", "done", "dropped"}
ROW = re.compile(r"^\| (\d{3}) \| \[([^\]]+)\]\(([^)]+)\) \| ([a-z]+) \| ([a-z]+) \| (B\d{2}) \| (.*?) \| (.*?) \|$")
ITEM = re.compile(r"^### ([AD]\d{3}) ")
REF = re.compile(r"^- 需求：(\d{3})$")


def main() -> int:
    errors: list[str] = []
    if not INDEX.exists():
        print(f"error: missing {INDEX}")
        return 1
    if not BACKLOG.exists():
        print(f"error: missing {BACKLOG}")
        return 1

    rows: dict[str, dict[str, str]] = {}
    for line in INDEX.read_text(encoding="utf-8").splitlines():
        m = ROW.match(line)
        if not m:
            continue
        rid, title, link, status, owner, batch, _accept, backlog_ref = m.groups()
        if rid in rows:
            errors.append(f"index: duplicate requirement {rid}")
        if status not in STATUS:
            errors.append(f"index: {rid} invalid status {status}")
        if not (REQ_DIR / link).exists():
            errors.append(f"index: {rid} card missing: {link}")
        rows[rid] = {"status": status, "backlog": backlog_ref.strip()}

    cards = {item.name[:3] for item in REQ_DIR.glob("[0-9][0-9][0-9]_*.md")}
    for rid in sorted(set(rows) - cards):
        errors.append(f"index: {rid} has no card file")
    for rid in sorted(cards - set(rows)):
        errors.append(f"card {rid} is not listed in index")

    items: dict[str, str] = {}
    current = ""
    for line in BACKLOG.read_text(encoding="utf-8").splitlines():
        head = ITEM.match(line)
        if head:
            current = head.group(1)
            items[current] = ""
            continue
        ref = REF.match(line)
        if ref and current:
            items[current] = ref.group(1)
    for item, rid in items.items():
        if not rid:
            errors.append(f"backlog {item}: missing '- 需求：<ID>' line")
        elif rid not in rows:
            errors.append(f"backlog {item}: unknown requirement {rid}")

    for rid, row in rows.items():
        declared = {x for x in row["backlog"].split() if x not in {"", "—"}}
        actual = {item for item, ref in items.items() if ref == rid}
        for missing in sorted(declared - actual):
            errors.append(f"index {rid}: declares {missing} but backlog does not cite it")
        for extra in sorted(actual - declared):
            errors.append(f"index {rid}: backlog cites {extra} but index does not list it")
        if row["status"] == "dropped" and actual:
            errors.append(f"index {rid}: status {row['status']} cannot own backlog items")

    for message in errors:
        print(f"ERROR {message}")
    if errors:
        print(f"FAILED requirements={len(rows)} cards={len(cards)} backlog={len(items)}")
        return 1
    print(f"OK requirements={len(rows)} cards={len(cards)} backlog={len(items)}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
