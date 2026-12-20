#!/usr/bin/env python3
"""Aggregate read-only platform status: requirements, decisions, designs, tree.

Parsing and enums stay single-sourced: requirement cards come from
consistency.parse_card, decisions from parse_decisions, designs from the
card design refs and rule headers, and the manifest tree from
validate.validate_tree.

collect_status is a pure function (no printing, no writes) so other commands
can reuse the same counts.
"""

from __future__ import annotations

import argparse
import json
import subprocess
import sys
from collections import Counter
from pathlib import Path
from typing import Any

CHECK_DIR = Path(__file__).resolve().parent
VALIDATOR_DIR = CHECK_DIR.parent / "validator"
PLATFORM_ROOT = CHECK_DIR.parent.parent

for _import_path in (CHECK_DIR, VALIDATOR_DIR):
    if str(_import_path) not in sys.path:
        sys.path.insert(0, str(_import_path))

import consistency  # noqa: E402  (sys.path bootstrapped above)
import validate  # noqa: E402

BUILD_STATUSES = {"accepted", "doing"}
BUILD_HAT = "dev"
CARD_GLOB = "[0-9][0-9][0-9]_*.md"


def _card_title(path: Path) -> str:
    """Return the first level-1 heading; used when the card carries no title field."""
    for line in path.read_text(encoding="utf-8").splitlines():
        if line.startswith("# "):
            return line[2:].strip()
    return ""


def _design_meta(rel: str) -> dict[str, str]:
    """Read design front matter with the header pattern owned by consistency.py."""
    meta: dict[str, str] = {}
    path = consistency.design_path(rel)
    try:
        lines = path.read_text(encoding="utf-8").splitlines()
    except OSError:
        return meta
    if not lines or lines[0].strip() != "<!--":
        return meta
    for line in lines[1:]:
        if line.strip() == "-->":
            break
        match = consistency.DESIGN_HEADER.match(line.strip())
        if match:
            meta[match.group(1)] = match.group(2).strip()
    return meta


def _git_facts() -> dict[str, Any]:
    """Read branch, toplevel and dirty count via rev-parse / status --porcelain only."""
    facts: dict[str, Any] = {"branch": None, "toplevel": None, "dirty_files": None}

    def run(*args: str) -> str | None:
        try:
            proc = subprocess.run(
                ["git", *args],
                cwd=str(consistency.WORKSPACE),
                capture_output=True,
                text=True,
                encoding="utf-8",
                errors="replace",
                timeout=20,
            )
        except (OSError, subprocess.SubprocessError):
            return None
        if proc.returncode != 0:
            return None
        return proc.stdout.strip()

    facts["branch"] = run("rev-parse", "--abbrev-ref", "HEAD")
    facts["toplevel"] = run("rev-parse", "--show-toplevel")
    porcelain = run("status", "--porcelain")
    if porcelain is not None:
        facts["dirty_files"] = sum(1 for line in porcelain.splitlines() if line.strip())
    return facts


def collect_status(root: Path | None = None) -> dict[str, Any]:
    """Collect every status section without printing or writing.

    root is the platform tree root (default: this checkout). Requirement,
    decision and design documents are always read through consistency so that
    counts cannot drift from the gate that validates them.
    """
    platform_root = (root or PLATFORM_ROOT).resolve()
    errors: list[str] = []
    cards: list[dict[str, Any]] = []
    open_items: list[dict[str, Any]] = []

    for path in sorted(consistency.REQ_DIR.glob(CARD_GLOB)):
        match = consistency.CARD.match(path.name)
        if not match:
            errors.append(f"{path.name}: file name must be NNN_topic.md")
            continue
        meta, tasks, card_errors = consistency.parse_card(path)
        errors.extend(card_errors)
        rid = match.group(1)
        title = meta.get("title") or _card_title(path)
        cards.append(
            {
                "id": rid,
                "title": title,
                "file": path.name,
                "status": meta.get("status", ""),
                "owner": meta.get("owner", ""),
                "priority": meta.get("priority", ""),
                "batch": meta.get("batch", ""),
                "labels": meta.get("labels", ""),
                "hats": consistency.split_list(meta.get("hats", "")),
                "design": meta.get("design", "").strip(),
                "depends": consistency.split_list(meta.get("depends", "")),
                "scope": consistency.split_list(meta.get("scope", "")),
                "hold": meta.get("hold", "").strip(),
                "items_total": len(tasks),
                "items_done": sum(1 for task in tasks if task["done"] == "x"),
            }
        )
        for task in tasks:
            if task["done"] != " ":
                continue
            open_items.append(
                {
                    "requirement": rid,
                    "requirement_title": title,
                    "title": task.get("title", ""),
                    "owner": task.get("owner", ""),
                    "state": task.get("状态", ""),
                    "acceptance": task.get("验收", ""),
                    "blocked_by": task.get("阻塞", ""),
                    "unblock": task.get("解除", ""),
                }
            )

    requirement_by_status = {name: 0 for name in sorted(consistency.STATUS)}
    for card in cards:
        if card["status"] in requirement_by_status:
            requirement_by_status[card["status"]] += 1

    decision_rows = consistency.parse_decisions(errors)
    decision_by_status = {name: 0 for name in sorted(consistency.DECISION_STATUS)}
    pending_decisions: list[dict[str, str]] = []
    for did, row in sorted(decision_rows.items()):
        if row["status"] in decision_by_status:
            decision_by_status[row["status"]] += 1
        if row["status"] == "pending":
            pending_decisions.append(
                {
                    "id": did,
                    "date": row["date"],
                    "target": row["target"],
                    "source": row["source"],
                    "landing": row["landing"],
                    "note": row["note"],
                }
            )

    design_requirements: dict[str, set[str]] = {}
    for card in cards:
        design = card.get("design") or ""
        if design and design != "—":
            design_requirements.setdefault(design, set()).add(card["id"])
    designs: list[dict[str, Any]] = []
    for rel in sorted(design_requirements):
        meta = _design_meta(rel)
        designs.append(
            {
                "path": rel,
                "status": meta.get("status", ""),
                "owner": meta.get("owner", ""),
                "updated": meta.get("updated", ""),
                "scope": meta.get("scope", ""),
                "requirements": sorted(design_requirements[rel]),
            }
        )
    design_by_status = Counter(design["status"] for design in designs)

    tree = validate.validate_tree(platform_root)
    warnings = list(tree.warnings)
    errors.extend(f"tree: {message}" for message in tree.errors)
    kind_counts = Counter(str(meta.get("kind", "?")) for meta in tree.manifests.values())
    status_counts = Counter(str(meta.get("status", "?")) for meta in tree.manifests.values())

    return {
        "requirements": {
            "total": len(cards),
            "by_status": requirement_by_status,
            "open_items": len(open_items),
            "cards": cards,
        },
        "open_items": open_items,
        "decisions": {
            "total": len(decision_rows),
            "by_status": decision_by_status,
            "pending": pending_decisions,
        },
        "designs": {
            "total": len(designs),
            "by_status": dict(sorted(design_by_status.items())),
            "active": [design for design in designs if design["status"] == "active"],
        },
        "tree": {
            "manifests": len(tree.manifests),
            "features": len(tree.features),
            "workflows": len(tree.workflows),
            "by_kind": dict(sorted(kind_counts.items())),
            "by_status": dict(sorted(status_counts.items())),
        },
        "git": _git_facts(),
        "warnings": warnings,
        "errors": errors,
    }


def find_card(status: dict[str, Any], rid: str) -> dict[str, Any] | None:
    for card in status["requirements"]["cards"]:
        if card["id"] == rid:
            return card
    return None


def requirement_items(status: dict[str, Any], rid: str) -> list[dict[str, str]]:
    return [item for item in status["open_items"] if item["requirement"] == rid]


def next_item(status: dict[str, Any], rid: str) -> dict[str, str] | None:
    items = requirement_items(status, rid)
    return items[0] if items else None


def preflight(status: dict[str, Any], rid: str, hat: str | None = None) -> dict[str, Any]:
    """Mirror the /ops-build gate: card exists, card status, open items, hat."""
    checks: list[dict[str, Any]] = []

    def add(check: str, ok: bool, detail: str) -> None:
        checks.append({"check": check, "ok": ok, "detail": detail})

    card = find_card(status, rid)
    if card is None:
        add("card", False, f"需求 {rid} 不存在")
        return {"requirement": rid, "ok": False, "checks": checks, "open_items": []}

    card_title = card["title"]
    card_file = card["file"]
    card_status = card["status"]
    total_items = card["items_total"]
    items = requirement_items(status, rid)
    add("card", True, f"{rid} {card_title}（{card_file}）")
    add("status", card_status in BUILD_STATUSES, f"状态={card_status}（需 accepted/doing）")
    hold = card.get("hold", "")
    add("hold", not hold or hold == "—", f"已挂起（hold={hold}）" if hold and hold != "—" else "未挂起")
    detail = f"未完成 {len(items)}/{total_items}" if total_items else "无执行项"
    add("open_items", bool(items), detail)
    if hat is None:
        add("hat", True, "未校验（未提供 --hat）")
    else:
        hats = card.get("hats") or [BUILD_HAT]
        ok = hat in hats
        add("hat", ok, f"当前帽子={hat}（卡 hats={','.join(hats)}）")

    return {
        "requirement": rid,
        "ok": all(check["ok"] for check in checks),
        "checks": checks,
        "open_items": items,
    }


def group_report(status: dict[str, Any], batch: str) -> dict[str, Any] | None:
    members = [card for card in status["requirements"]["cards"] if card["batch"] == batch]
    if not members:
        return None
    return {
        "group": batch,
        "state": consistency.group_state([card["status"] for card in members]),
        "legacy": batch in consistency.LEGACY_BATCHES,
        "held": [card["id"] for card in members if card.get("hold") and card["hold"] != "—"],
        "waves": consistency.plan_waves(members),
        "cards": members,
    }


def render_group(status: dict[str, Any], batch: str) -> str:
    report = group_report(status, batch)
    if report is None:
        return f"分组 {batch} 不存在"
    members = report["cards"]
    waves = report["waves"]
    lines = [
        f"## 分组 {report['group']} · 状态 {report['state']} · legacy {'是' if report['legacy'] else '否'} · 共 {len(members)} 张卡"
    ]
    shape = " → ".join("[" + ",".join(member["id"] for member in wave["cards"]) + "]" for wave in waves)
    lines.append(f"波次：{shape}")
    by_id = {card["id"]: card for card in members}
    for index, wave in enumerate(waves, start=1):
        detail = "、".join(f"{member['id']}（{member['reason']}）" for member in wave["cards"])
        lines.append(f"- 波次 {index}：{detail}")
    for wave in waves:
        for member in wave["cards"]:
            card = by_id[member["id"]]
            held = f" · 挂起 {card['hold']}" if card.get("hold") and card["hold"] != "—" else ""
            lines.append(
                f"  {card['id']} {card['title']} · {card['status']} · {card['items_done']}/{card['items_total']}{held}"
            )
    return "\n".join(lines)


def _counts(counts: dict[str, int]) -> str:
    parts = [f"{name}={value}" for name, value in counts.items()]
    return " · ".join(parts) if parts else "—"


def render_text(status: dict[str, Any]) -> str:
    lines: list[str] = []
    git = status["git"]
    branch = git["branch"] or "未取到"
    dirty_value = git["dirty_files"]
    dirty = "未取到" if dirty_value is None else str(dirty_value)
    lines.append(f"# 平台状态 · branch={branch} · 脏文件={dirty}")
    lines.append("")

    requirements = status["requirements"]
    card_total = requirements["total"]
    lines.append(f"## 1 需求状态 · 共 {card_total} 张卡")
    lines.append(_counts(requirements["by_status"]))
    if not requirements["cards"]:
        lines.append("（无需求卡）")
    for card in requirements["cards"]:
        rid = card["id"]
        title = card["title"]
        state = card["status"]
        owner = card["owner"]
        batch = card["batch"]
        done = card["items_done"]
        item_total = card["items_total"]
        lines.append(f"- {rid} {title} · {state} · {owner} · {batch} · {done}/{item_total}")
    lines.append("")

    open_items = status["open_items"]
    lines.append(f"## 2 未完成执行项 · 共 {len(open_items)} 条")
    if not open_items:
        lines.append("（无未完成执行项）")
    current = ""
    for item in open_items:
        item_rid = item["requirement"]
        req_title = item["requirement_title"]
        if item_rid != current:
            current = item_rid
            lines.append(f"[{item_rid}] {req_title}")
        blocked = item["blocked_by"] or "—"
        unblock = item["unblock"] or "—"
        title = item["title"]
        owner = item["owner"]
        state = item["state"]
        acceptance = item["acceptance"]
        lines.append(f"- {title} · owner={owner} · 状态={state} · 阻塞={blocked} · 解除={unblock}")
        lines.append(f"  验收={acceptance}")
    lines.append("")

    decisions = status["decisions"]
    pending = decisions["pending"]
    decision_total = decisions["total"]
    lines.append(f"## 3 Pending 决策 · 共 {len(pending)} 条（全部 {decision_total} 条）")
    if not pending:
        lines.append("（无 pending 决策）")
    for decision in pending:
        did = decision["id"]
        day = decision["date"]
        target = decision["target"]
        source = decision["source"]
        landing = decision["landing"]
        note = decision["note"] or "—"
        lines.append(f"- {did} {day} · target={target} · 来源={source} · 落点={landing} · 备注={note}")
    lines.append("")

    designs = status["designs"]
    active = designs["active"]
    design_total = designs["total"]
    lines.append(f"## 4 Active 设计 · 共 {len(active)} 份（全部 {design_total} 份）")
    if not active:
        lines.append("（无 active 设计）")
    for design in active:
        path = design["path"]
        owner = design["owner"]
        related = ",".join(design["requirements"]) or "—"
        lines.append(f"- {path} · owner={owner} · 需求={related}")
    lines.append("")

    tree = status["tree"]
    manifests = tree["manifests"]
    features = tree["features"]
    workflows = tree["workflows"]
    lines.append("## 5 Manifest / Feature / Workflow")
    lines.append(f"- manifests={manifests} features={features} workflows={workflows}")
    lines.append("- by kind: " + _counts(tree["by_kind"]))
    lines.append("- by status: " + _counts(tree["by_status"]))

    if status["warnings"] or status["errors"]:
        lines.append("")
        lines.append("## 读侧告警")
        for message in status["warnings"]:
            lines.append(f"- WARN {message}")
        for message in status["errors"]:
            lines.append(f"- ERROR {message}")
    return "\n".join(lines)


def render_next(status: dict[str, Any], rid: str) -> str:
    card = find_card(status, rid)
    if card is None:
        return f"需求 {rid} 不存在"
    items = requirement_items(status, rid)
    title = card["title"]
    state = card["status"]
    owner = card["owner"]
    done = card["items_done"]
    item_total = card["items_total"]
    head = f"需求 {rid} {title} · {state} · owner={owner} · {done}/{item_total}"
    if not items:
        return head + "\n无未完成执行项"
    item = items[0]
    blocked = item["blocked_by"] or "—"
    unblock = item["unblock"] or "—"
    extra = f" 阻塞={blocked} 解除={unblock}"
    item_title = item["title"]
    item_owner = item["owner"]
    item_state = item["state"]
    acceptance = item["acceptance"]
    return "\n".join(
        [
            head,
            f"下一个未完成项 1/{len(items)}：{item_title}",
            f"  owner={item_owner} 状态={item_state}{extra}",
            f"  验收={acceptance}",
        ]
    )


def render_preflight(result: dict[str, Any]) -> str:
    mark = "ok" if result["ok"] else "fail"
    rid = result["requirement"]
    lines = [f"[{mark}] 需求 {rid}"]
    for check in result["checks"]:
        name = check["check"]
        detail = check["detail"]
        flag = "ok  " if check["ok"] else "fail"
        lines.append(f"  [{flag}] {name:<11} {detail}")
    items = result["open_items"]
    if items:
        lines.append("未完成执行项：")
        for index, item in enumerate(items, start=1):
            blocked = item["blocked_by"]
            extra = f" 阻塞={blocked}" if blocked else ""
            item_title = item["title"]
            item_owner = item["owner"]
            item_state = item["state"]
            lines.append(f"  {index}. {item_title} · owner={item_owner} · 状态={item_state}{extra}")
    return "\n".join(lines)


def _configure_stdout() -> None:
    if hasattr(sys.stdout, "reconfigure"):
        try:
            sys.stdout.reconfigure(encoding="utf-8", newline="\n")
        except (ValueError, OSError):
            pass


def _emit_json(payload: Any) -> None:
    print(json.dumps(payload, ensure_ascii=False, indent=2, sort_keys=False))


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Aggregate read-only platform status")
    parser.add_argument("--json", action="store_true", help="stable machine-readable output")
    parser.add_argument("--root", type=Path, default=None, help="platform tree root (default: this checkout)")
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--next", metavar="NNN", help="first unfinished execution item of a requirement")
    mode.add_argument("--preflight", metavar="NNN", help="/ops-build pre-flight gate for a requirement")
    mode.add_argument("--group", metavar="BNN", help="delivery plan for a batch group")
    parser.add_argument("--hat", "--role", dest="hat", choices=sorted(consistency.ROLES), help="active hat, used by --preflight")
    args = parser.parse_args(argv)

    _configure_stdout()
    status = collect_status(args.root)

    if args.next:
        if args.json:
            _emit_json(
                {
                    "requirement": args.next,
                    "card": find_card(status, args.next),
                    "next": next_item(status, args.next),
                }
            )
        else:
            print(render_next(status, args.next))
        return 0

    if args.group:
        report = group_report(status, args.group)
        if args.json:
            _emit_json(report if report is not None else {"group": args.group, "error": "not found"})
        else:
            print(render_group(status, args.group))
        return 0 if report is not None else 1

    if args.preflight:
        result = preflight(status, args.preflight, args.hat)
        if args.json:
            _emit_json(result)
        else:
            print(render_preflight(result))
        return 0 if result["ok"] else 1

    if args.json:
        _emit_json(status)
    else:
        print(render_text(status))
    return 0


if __name__ == "__main__":
    sys.exit(main())
