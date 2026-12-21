#!/usr/bin/env python3
"""Render platform entities and documents from templates.

Usage:
  scaffold.py module <context> <subject> [options]
  scaffold.py dimension <entity-path> <name> [--entry FILE]
  scaffold.py workflow <context> <name> [--title T] [--capability ID]
  scaffold.py doc <kind> <path> [--title T] [--owner O] [--status S]
  scaffold.py release <topic> [--version V]
  scaffold.py req <topic> --batch BNN [--title T]
"""

from __future__ import annotations

import argparse
import datetime
import json
import re
import sys
from pathlib import Path

PLATFORM = Path(__file__).resolve().parents[2]
TEMPLATE = Path(__file__).resolve().parent / "template"
AGENTS_D = PLATFORM.parent / "AGENTS.d"

NAME = re.compile(r"^[a-z][a-z0-9]*$")
CONTEXTS = {
    "module": {"server", "network", "os", "service", "cluster", "cloud"},
    "core": {"runtime", "api", "store", "registry", "ai", "shell", "config", "plugin"},
    "flow": {"server", "k8s", "cloud"},
}
DOC_DIRS = {
    "workspace": "rules/workspace",
    "agent": "rules/workspace/agent",
    "project": "rules/workspace/project",
    "requirement": "rules/workspace/requirement",
    "document": "rules/workspace/document",
}
DIMENSION_PAYLOAD = {
    "backend": ("{name}.py", "\"\"\"{title} backend. TODO.\"\"\"\n"),
    "frontend": ("index.md", "# {title}\n\n- TODO\n"),
    "db": ("schema.sql", "-- {title} schema. TODO.\n"),
    "commands": ("{name}.yaml", "commands: {{}}\n"),
    "queries": ("{name}.sql", "-- {title} queries. TODO.\n"),
    "rules": ("{name}.yaml", "rules: []\n"),
    "checks": ("standard.yaml", "checks: []\n"),
}
DEFAULT_DIMENSIONS = ["backend", "frontend", "db", "commands", "queries", "rules", "checks"]


def fail(message: str) -> None:
    print(f"error: {message}", file=sys.stderr)
    raise SystemExit(1)


def check_name(value: str, label: str) -> str:
    if not NAME.match(value):
        fail(f"{label} must match [a-z][a-z0-9]*, got {value!r}")
    return value


def render(node, mapping: dict):
    if isinstance(node, dict):
        return {k: render(v, mapping) for k, v in node.items()}
    if isinstance(node, list):
        return [render(v, mapping) for v in node]
    if isinstance(node, str):
        key = node.strip()
        if key.startswith("{{") and key.endswith("}}") and " " not in key:
            name = key[2:-2]
            if name in mapping:
                value = mapping[name]
                if not isinstance(value, str):
                    return value
        for name, value in mapping.items():
            if isinstance(value, str):
                node = node.replace("{{" + name + "}}", value)
        return node
    return node


def load_template(name: str):
    path = TEMPLATE / name
    if not path.exists():
        fail(f"template missing: {path}")
    if name.endswith(".json"):
        return json.loads(path.read_text(encoding="utf-8"))
    return path.read_text(encoding="utf-8")


def display(path: Path) -> str:
    for base in (PLATFORM, PLATFORM.parent):
        try:
            return str(path.relative_to(base))
        except ValueError:
            continue
    return str(path)


def write_text(path: Path, content: str) -> None:
    if path.exists():
        fail(f"refusing to overwrite: {path}")
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(content, encoding="utf-8")
    print(f"created {display(path)}")


def write_json(path: Path, data) -> None:
    write_text(path, json.dumps(data, ensure_ascii=False, indent=2) + "\n")


def dot_id(entity_path: str) -> str:
    return "platform." + entity_path.replace("/", ".")


def humanize(token: str) -> str:
    return token


def cmd_module(args) -> None:
    context = check_name(args.context, "context")
    subject = check_name(args.subject, "subject")
    if args.core:
        if context not in CONTEXTS["core"]:
            fail(f"unknown core context {context!r}")
        entity_path = f"core/{context}/{subject}"
        parent = f"core/{context}"
        domain = args.domain or "platform"
    else:
        if context not in CONTEXTS["module"]:
            fail(f"unknown module context {context!r}")
        entity_path = f"module/{context}/{subject}"
        parent = f"module/{context}"
        domain = args.domain or args.context

    target = PLATFORM / entity_path
    if target.exists():
        fail(f"target exists: {entity_path}")

    names = [check_name(x, "dimension") for x in split(args.dimensions)] or DEFAULT_DIMENSIONS
    features = [check_name(x, "feature") for x in split(args.features)] or ["inventory"]
    entity_id = dot_id(entity_path)

    dim_entries = {}
    for name in names:
        entry, _payload = DIMENSION_PAYLOAD.get(name, (f"{name}.md", "# {title}\n\n- TODO\n"))
        dim_entries[name] = entry.format(name=name)
    dimensions_map = {n: {"path": n, "entry": dim_entries[n]} for n in names}
    feature_list = [
        {
            "id": f"{entity_id}.{f}",
            "title": args.title,
            "mode": args.mode,
            "progress": "step",
            "dimensions": names,
            "requires_confirmation": False,
        }
        for f in features
    ]

    manifest = load_template("module.manifest.json")
    manifest = render(
        manifest,
        {
            "id": entity_id,
            "path": entity_path,
            "title": args.title,
            "description": args.description,
            "parent": parent,
            "domain": domain,
            "type": args.type or subject,
            "tag": args.tag or args.context,
            "strength": args.strength,
            "responsibility": args.description,
            "dimensions": dimensions_map,
            "features": feature_list,
        },
    )
    write_json(target / "00_manifest.json", manifest)

    for name in names:
        entry, payload = DIMENSION_PAYLOAD.get(name, (f"{name}.md", "# {title}\n\n- TODO\n"))
        entry_name = dim_entries[name]
        write_text(target / name / entry_name, payload.format(name=subject, title=args.title))

    print(f"\nnext: cd project && make check")


def cmd_dimension(args) -> None:
    entity_path = args.entity.strip("/")
    name = check_name(args.name, "dimension")
    entity_dir = PLATFORM / entity_path
    if not (entity_dir / "00_manifest.json").exists():
        fail(f"entity manifest missing: {entity_path}")
    entity = json.loads((entity_dir / "00_manifest.json").read_text(encoding="utf-8"))
    target = entity_dir / name
    if target.exists():
        fail(f"target exists: {entity_path}/{name}")

    entry, payload = DIMENSION_PAYLOAD.get(name, (f"{name}.md", "# {title}\n\n- TODO\n"))
    entry_name = args.entry or entry.format(name=name)
    write_text(target / entry_name, payload.format(name=name, title=entity["title"]))

    entity.setdefault("dimensions", {})[name] = {"path": name, "entry": entry_name}
    (entity_dir / "00_manifest.json").write_text(
        json.dumps(entity, ensure_ascii=False, indent=2) + "\n", encoding="utf-8"
    )
    print(f"updated {entity_path}/00_manifest.json dimensions")
    print("\nnext: cd project && make check")


def cmd_workflow(args) -> None:
    context = check_name(args.context, "context")
    name = check_name(args.name, "name")
    if context not in CONTEXTS["flow"]:
        fail(f"unknown flow context {context!r}")
    entity_path = f"flow/{context}/{name}"
    target = PLATFORM / entity_path
    if target.exists():
        fail(f"target exists: {entity_path}")
    entity_id = dot_id(entity_path)
    capability = args.capability or "platform.<entity>.<feature>"

    write_json(
        target / "00_manifest.json",
        render(
            load_template("workflow.manifest.json"),
            {
                "id": entity_id,
                "path": entity_path,
                "title": args.title,
                "description": args.description,
                "parent": f"flow/{context}",
                "tag": context,
            },
        ),
    )
    yaml_text = render(
        load_template("workflow.yaml"),
        {
            "id": entity_id,
            "title": args.title,
            "description": args.description,
            "input": "input",
            "step": "collect",
            "step_title": "采集",
            "capability": capability,
            "output": "collected",
            "result": "report",
        },
    )
    write_text(target / "workflow.yaml", yaml_text)
    print("\nnext: 补齐 capability 与 inputs，然后 cd project && make check")


def cmd_requirement(args) -> None:
    req_dir = AGENTS_D / "requirements"
    req_dir.mkdir(parents=True, exist_ok=True)
    existing = []
    for base in (req_dir, req_dir / "archive"):
        if base.exists():
            existing.extend(p.name for p in base.glob("[0-9][0-9][0-9]_*.md"))
    next_id = "001" if not existing else f"{max(int(name[:3]) for name in existing) + 1:03d}"
    topic = check_name(args.topic, "topic")
    target = req_dir / f"{next_id}_{topic}.md"
    if target.exists():
        fail(f"requirement exists: {target}")

    write_text(
        target,
        render(
            load_template("requirement.md"),
            {
                "id": next_id,
                "status": args.status,
                "owner": args.owner,
                "batch": args.batch,
                "labels": args.labels,
                "priority": args.priority,
                "targets": args.targets,
                "hats": args.hats,
                "actions": args.actions,
                "updated": datetime.date.today().isoformat(),
                "depends": args.depends,
                "scope": args.scope,
                "source": args.source,
                "title": args.title,
                "design": args.design,
                "timestamp": datetime.datetime.now().strftime("%Y-%m-%d %H:%M"),
            },
        ),
    )
    print("next: 补齐时间线与标准需求卡，然后 make index")

def cmd_doc(args) -> None:
    kind = args.kind
    if kind not in DOC_DIRS:
        fail(f"unknown doc kind {kind!r}; choose from {sorted(DOC_DIRS)}")
    rel = args.path.strip("/")
    if not rel.endswith(".md"):
        rel += ".md"
    target = AGENTS_D / DOC_DIRS[kind] / rel
    scope = (Path(DOC_DIRS[kind]) / rel).parent.as_posix()
    if scope.startswith("rules/"):
        scope = scope[len("rules/"):]
    write_text(
        target,
        render(
            load_template("doc.md"),
            {
                "status": args.status,
                "owner": args.owner,
                "scope": scope,
                "updated": datetime.date.today().isoformat(),
                "title": args.title,
                "summary": args.summary,
            },
        ),
    )


def cmd_release(args) -> None:
    topic = check_name(args.topic, "topic")
    version = args.version
    target = AGENTS_D / "requirements" / f"release_{topic}.md"
    write_text(
        target,
        render(
            load_template("release.md"),
            {
                "version": version,
                "tag": f"v{version}",
                "updated": datetime.date.today().isoformat(),
            },
        ),
    )


def split(value: str | None) -> list[str]:
    if not value:
        return []
    return [x.strip() for x in value.split(",") if x.strip()]


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Render platform entities from templates")
    sub = parser.add_subparsers(dest="command", required=True)

    module = sub.add_parser("module", help="create module or core entity")
    module.add_argument("context")
    module.add_argument("subject")
    module.add_argument("--core", action="store_true", help="create under core/ instead of module/")
    module.add_argument("--title")
    module.add_argument("--description", default="TODO: 写出边界：负责什么，不负责什么。")
    module.add_argument("--domain", default=None)
    module.add_argument("--type", default=None)
    module.add_argument("--tag", default=None)
    module.add_argument("--mode", default="async", choices=["sync", "async", "schedule", "event", "workflow", "interactive", "stream"])
    module.add_argument("--strength", default="weak", choices=["weak", "strong"])
    module.add_argument("--dimensions", default=None)
    module.add_argument("--features", default=None)

    dimension = sub.add_parser("dimension", help="add a dimension to an existing entity")
    dimension.add_argument("entity", help="entity path, e.g. module/server/bmc")
    dimension.add_argument("name")
    dimension.add_argument("--entry", default=None)

    workflow = sub.add_parser("workflow", help="create a flow entity")
    workflow.add_argument("context")
    workflow.add_argument("name")
    workflow.add_argument("--title")
    workflow.add_argument("--description", default="TODO: 说明串联哪些对象、输出什么证据。")
    workflow.add_argument("--capability", default=None)

    req = sub.add_parser("req", help="create a requirement card and append it to the index")
    req.add_argument("topic")
    req.add_argument("--title")
    req.add_argument("--owner", default="lead")
    req.add_argument("--batch", default="B06")
    req.add_argument("--status", default="accepted", choices=["accepted", "doing", "done", "dropped"])
    req.add_argument("--depends", default="—")
    req.add_argument("--scope", default="—")
    req.add_argument("--source", default="human 请求")
    req.add_argument("--targets", default="project", help="agent, project, workspace; comma separated")
    req.add_argument("--hats", default="lead", help="lead, dev, review, release; comma separated")
    req.add_argument("--actions", default="design", help="design, migrate, implement, verify; comma separated")
    req.add_argument("--design", default="—")
    req.add_argument("--labels", default="—")
    req.add_argument("--priority", default="p2", choices=["p0", "p1", "p2"])

    doc = sub.add_parser("doc", help="create an AGENTS.d document with header")
    doc.add_argument("kind", choices=sorted(DOC_DIRS))
    doc.add_argument("path")
    doc.add_argument("--title")
    doc.add_argument("--summary", default="TODO: 一句话结论。")
    doc.add_argument("--owner", default="lead")
    doc.add_argument("--status", default="draft", choices=["draft", "active"])

    release = sub.add_parser("release", help="create a release note")
    release.add_argument("topic")
    release.add_argument("--version", default="0.1.0")

    args = parser.parse_args(argv)
    if args.command == "module":
        args.title = args.title or args.subject
        cmd_module(args)
    elif args.command == "dimension":
        cmd_dimension(args)
    elif args.command == "workflow":
        args.title = args.title or args.name
        cmd_workflow(args)
    elif args.command == "req":
        args.title = args.title or args.topic
        cmd_requirement(args)
    elif args.command == "doc":
        args.title = args.title or Path(args.path).stem
        cmd_doc(args)
    elif args.command == "release":
        cmd_release(args)
    return 0


if __name__ == "__main__":
    sys.exit(main())
