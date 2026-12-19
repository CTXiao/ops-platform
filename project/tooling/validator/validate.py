#!/usr/bin/env python3
"""Validate the platform tree, feature/dimension contracts, and workflows."""

from __future__ import annotations

import argparse
import json
import re
import sys
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any

import yaml

try:
    import jsonschema
except ImportError:  # pragma: no cover - CI installs requirements.txt
    jsonschema = None

SCHEMA_DIR = Path(__file__).resolve().parent / "schema"


STATUSES = {"draft", "active", "frozen", "archived"}
OWNERS = {"lead", "dev", "review", "release", "human"}
KINDS = {"platform", "component", "module", "workflow", "extension", "support", "runtime"}
MODES = {"sync", "async", "schedule", "event", "workflow", "interactive", "stream"}
PROGRESS = {"module", "task", "step"}
APPLICABILITY_DIMS = {"vendor", "os_family", "os_distro", "version_range", "service_type", "cluster_type", "k8s_version_range"}
NAME_RE = re.compile(r"^[a-z][a-z0-9]*$")
NAMESPACES = {
    "core", "module", "flow", "extension", "tooling",
    "core/runtime", "core/api", "core/store", "core/registry", "core/ai", "core/shell", "core/config", "core/plugin",
    "module/server", "module/network", "module/os", "module/service", "module/cluster", "module/cloud",
    "flow/server", "flow/k8s", "flow/cloud",
}
PAYLOAD = {
    "cmd", "internal", "src", "schema", "node_modules", "dist", "__pycache__",
    "backend", "frontend", "db", "rules", "commands", "queries", "checks",
}
REQUIRED = {
    "schema_version", "id", "path", "kind", "title", "description", "owner",
    "status", "parent", "entity", "allowed_child_kinds", "dimensions", "features", "checks",
}
FEATURE_REQUIRED = {"id", "title", "mode", "progress", "dimensions"}


@dataclass
class Result:
    errors: list[str] = field(default_factory=list)
    warnings: list[str] = field(default_factory=list)
    manifests: dict[str, dict[str, Any]] = field(default_factory=dict)
    features: dict[str, dict[str, Any]] = field(default_factory=dict)
    workflows: dict[str, dict[str, Any]] = field(default_factory=dict)
    pending_workflows: list[tuple[Path, str]] = field(default_factory=list)

    def error(self, msg: str) -> None:
        self.errors.append(msg)

    def warn(self, msg: str) -> None:
        self.warnings.append(msg)

    @property
    def ok(self) -> bool:
        return not self.errors


def load_schema(name: str) -> dict[str, Any] | None:
    if jsonschema is None:
        return None
    path = SCHEMA_DIR / name
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except Exception:
        return None


def check_schema(data: Any, schema: dict[str, Any] | None, where: str, result: Result) -> None:
    if schema is None:
        return
    validator = jsonschema.Draft202012Validator(schema)
    for error in sorted(validator.iter_errors(data), key=lambda e: list(e.path)):
        location = ".".join(str(x) for x in error.path) or "<root>"
        result.error(f"{where}: schema {location}: {error.message}")


def load_json(path: Path, result: Result) -> dict[str, Any] | None:
    try:
        data = json.loads(path.read_text(encoding="utf-8"))
    except Exception as exc:
        result.error(f"{path}: invalid JSON: {exc}")
        return None
    if not isinstance(data, dict):
        result.error(f"{path}: top-level JSON must be an object")
        return None
    return data


def load_yaml(path: Path, result: Result) -> dict[str, Any] | None:
    try:
        data = yaml.safe_load(path.read_text(encoding="utf-8"))
    except Exception as exc:
        result.error(f"{path}: invalid YAML: {exc}")
        return None
    if not isinstance(data, dict):
        result.error(f"{path}: top-level YAML must be an object")
        return None
    return data


def require(data: dict[str, Any], keys: set[str], where: str, result: Result) -> None:
    for key in sorted(keys):
        if key not in data:
            result.error(f"{where}: missing required field '{key}'")


def text(data: dict[str, Any], key: str, where: str, result: Result) -> str | None:
    value = data.get(key)
    if not isinstance(value, str) or not value.strip():
        result.error(f"{where}: '{key}' must be a non-empty string")
        return None
    return value


def check_applicability(value: Any, where: str, result: Result) -> None:
    if value is None:
        return
    if not isinstance(value, dict):
        result.error(f"{where}: applicability must be an object")
        return
    strength = value.get("strength")
    if strength not in {"weak", "strong"}:
        result.error(f"{where}: applicability.strength must be weak or strong")
        return
    if strength == "strong":
        dims = [k for k in APPLICABILITY_DIMS if isinstance(value.get(k), list) and value.get(k)]
        if not dims:
            result.error(f"{where}: strong applicability requires at least one dimension")


DESC_FILLER = ("对象卡片", "完整参考", "TODO", "待补充")
BOUNDARY_KINDS = {"platform", "component", "module"}


def check_description(data: dict[str, Any], where: str, result: Result) -> None:
    desc = data.get("description")
    if not isinstance(desc, str):
        return
    value = desc.strip()
    title = str(data.get("title") or "").strip()
    if not value:
        result.error(f"{where}: description must not be empty")
        return
    if value == title:
        result.error(f"{where}: description repeats title")
    if len(value) < 8:
        result.error(f"{where}: description too short to carry meaning")
    if len(value) > 200:
        result.error(f"{where}: description longer than 200 chars")
    for token in DESC_FILLER:
        if token in value:
            result.error(f"{where}: description contains filler '{token}'")
    if data.get("kind") in BOUNDARY_KINDS and "；" not in value:
        result.error(f"{where}: entity description must include a boundary clause separated by a fullwidth semicolon")


def expected_id(path: str) -> str:
    return "platform" if path == "" else "platform." + path.replace("/", ".")


def resolve(base: Path, rel: str, where: str, result: Result) -> Path | None:
    candidate = (base / rel).resolve()
    try:
        candidate.relative_to(base.resolve())
    except ValueError:
        result.error(f"{where}: path escapes node: {rel}")
        return None
    if not candidate.exists():
        result.error(f"{where}: referenced file does not exist: {rel}")
        return None
    return candidate


def check_manifest(data: dict[str, Any], path: Path, root: Path, all_data: dict[str, dict[str, Any]], result: Result) -> None:
    where = str(path)
    require(data, REQUIRED, where, result)
    if data.get("schema_version") != "2.0":
        result.error(f"{where}: schema_version must be 2.0")
    rel = path.parent.relative_to(root).as_posix()
    if rel == ".":
        rel = ""
    if data.get("path") != rel:
        result.error(f"{where}: path must be '{rel}'")
    if data.get("id") != expected_id(rel):
        result.error(f"{where}: id must be '{expected_id(rel)}'")
    if rel:
        for part in rel.split("/"):
            if not NAME_RE.match(part):
                result.error(f"{where}: path segment '{part}' must be a single lowercase token")
    kind = data.get("kind")
    if kind not in KINDS:
        result.error(f"{where}: invalid kind '{kind}'")
    if rel == "" and kind != "platform":
        result.error(f"{where}: root manifest must be kind=platform")
    if rel != "" and kind == "platform":
        result.error(f"{where}: only root may be kind=platform")
    if data.get("owner") not in OWNERS:
        result.error(f"{where}: invalid owner '{data.get('owner')}'")
    if data.get("status") not in STATUSES:
        result.error(f"{where}: invalid status '{data.get('status')}'")
    entity = data.get("entity")
    if not isinstance(entity, dict) or not isinstance(entity.get("domain"), str) or not isinstance(entity.get("type"), str):
        result.error(f"{where}: entity.domain/type required")
    check_description(data, where, result)
    check_applicability(data.get("applicability"), where, result)
    responsibilities = data.get("responsibilities")
    if responsibilities is not None and (not isinstance(responsibilities, list) or not all(isinstance(x, str) and x for x in responsibilities)):
        result.error(f"{where}: responsibilities must be a non-empty string array")
    if kind == "module" and data.get("status") == "active":
        if not responsibilities:
            result.error(f"{where}: active module requires responsibilities")
        has_child = any(item.get("parent") == rel for item in all_data.values())
        if not data.get("features") and not has_child:
            result.error(f"{where}: active module requires features or child modules")
    allowed = data.get("allowed_child_kinds")
    if not isinstance(allowed, list):
        result.error(f"{where}: allowed_child_kinds must be an array")
    parent = data.get("parent")
    if rel == "":
        if parent is not None:
            result.error(f"{where}: root parent must be null")
    else:
        if not isinstance(parent, str):
            result.error(f"{where}: parent must be a path string")
        elif parent not in all_data and parent not in NAMESPACES:
            result.error(f"{where}: parent '{parent}' is neither entity nor registered namespace")
        elif parent in all_data:
            parent_allowed = all_data[parent].get("allowed_child_kinds", [])
            if isinstance(parent_allowed, list) and kind not in parent_allowed:
                result.error(f"{where}: kind '{kind}' not allowed under '{parent}'")

    dimensions = data.get("dimensions")
    if not isinstance(dimensions, dict):
        result.error(f"{where}: dimensions must be an object")
        dimensions = {}
    for name, ref in dimensions.items():
        dwhere = f"{where} dimensions.{name}"
        if not isinstance(ref, dict):
            result.error(f"{dwhere}: dimension ref must be an object")
            continue
        rel_path = ref.get("path")
        if not isinstance(rel_path, str) or not rel_path:
            result.error(f"{dwhere}: path required")
            continue
        dim_dir = (path.parent / rel_path).resolve()
        try:
            dim_dir.relative_to(root)
        except ValueError:
            result.error(f"{dwhere}: path escapes tree")
            continue
        if not dim_dir.is_dir():
            result.error(f"{dwhere}: dimension directory missing: {rel_path}")
            continue
        entry = ref.get("entry")
        if entry is not None:
            if not isinstance(entry, str) or not entry:
                result.error(f"{dwhere}: entry must be a non-empty string")
            else:
                resolve(dim_dir, entry, dwhere, result)

    features = data.get("features")
    if not isinstance(features, list):
        result.error(f"{where}: features must be an array")
        features = []
    seen: set[str] = set()
    for feature in features:
        fwhere = f"{where} feature[{feature.get('id', '?') if isinstance(feature, dict) else '?'}]"
        if not isinstance(feature, dict):
            result.error(f"{where}: feature entries must be objects")
            continue
        require(feature, FEATURE_REQUIRED, fwhere, result)
        fid = feature.get("id")
        if not isinstance(fid, str) or not fid:
            continue
        if fid in result.features:
            result.error(f"{fwhere}: duplicate feature id '{fid}'")
        result.features[fid] = feature
        if "-" in fid or "_" in fid:
            result.error(f"{fwhere}: feature id must not contain '-' or '_'")
        if not fid.startswith(expected_id(rel) + "."):
            result.error(f"{fwhere}: feature id must start with '{expected_id(rel)}.'")
        if not NAME_RE.match(fid.rsplit(".", 1)[-1]):
            result.error(f"{fwhere}: feature name must be a single lowercase token")
        if feature.get("mode") not in MODES:
            result.error(f"{fwhere}: invalid mode '{feature.get('mode')}'")
        if feature.get("progress") not in PROGRESS:
            result.error(f"{fwhere}: invalid progress '{feature.get('progress')}'")
        dims = feature.get("dimensions")
        if not isinstance(dims, list):
            result.error(f"{fwhere}: dimensions must be an array")
            dims = []
        for dim in dims:
            if dim not in dimensions:
                result.error(f"{fwhere}: dimension '{dim}' not declared on node")
        if feature.get("mode") == "interactive" and feature.get("requires_confirmation") is not True:
            result.warn(f"{fwhere}: interactive feature should require confirmation")
        for key in ("inputs", "outputs", "config", "secrets", "permissions", "audit"):
            value = feature.get(key)
            if value is not None and not isinstance(value, list):
                result.error(f"{fwhere}: {key} must be an array")
        secret_refs = feature.get("secrets")
        for ref in secret_refs if isinstance(secret_refs, list) else []:
            if not isinstance(ref, str) or not re.match(r"^(vault|env|secret|ref)://", ref):
                result.error(f"{fwhere}: secret must be a reference like vault://...")
        workflow = feature.get("workflow")
        if workflow:
            resolve(path.parent, workflow, fwhere, result)

    checks = data.get("checks")
    if not isinstance(checks, list):
        result.error(f"{where}: checks must be an array")
    else:
        for check in checks:
            if isinstance(check, dict) and isinstance(check.get("file"), str):
                resolve(path.parent, check["file"], where, result)

    if kind == "workflow":
        workflow = data.get("workflow")
        if not isinstance(workflow, str):
            result.error(f"{where}: workflow path required")
        else:
            wf = resolve(path.parent, workflow, where, result)
            if wf:
                result.pending_workflows.append((wf, expected_id(rel)))


WORKFLOW_SCHEMA = load_schema("workflow.schema.json")


def validate_workflow(path: Path, expected: str, result: Result) -> None:
    data = load_yaml(path, result)
    if data is None:
        return
    where = str(path)
    check_schema(data, WORKFLOW_SCHEMA, where, result)
    require(data, {"schema_version", "id", "title", "steps"}, where, result)
    if data.get("schema_version") != "1.0":
        result.error(f"{where}: schema_version must be 1.0")
    if data.get("id") != expected:
        result.error(f"{where}: workflow id must equal manifest id '{expected}'")
    if data.get("id") in result.workflows:
        result.error(f"{where}: duplicate workflow id '{data.get('id')}'")
    steps = data.get("steps")
    if not isinstance(steps, list) or not steps:
        result.error(f"{where}: steps must be non-empty")
        return
    ids: set[str] = set()
    deps: dict[str, list[str]] = {}
    for step in steps:
        if not isinstance(step, dict):
            result.error(f"{where}: step must be object")
            continue
        sid = step.get("id")
        if not isinstance(sid, str) or not sid:
            result.error(f"{where}: step id required")
            continue
        if sid in ids:
            result.error(f"{where}: duplicate step '{sid}'")
        ids.add(sid)
        capability = step.get("capability")
        if capability not in result.features:
            result.error(f"{where}: unknown capability '{capability}' in step '{sid}'")
        depends = step.get("depends_on", [])
        if not isinstance(depends, list):
            result.error(f"{where}: depends_on must be array in '{sid}'")
            depends = []
        deps[sid] = [str(d) for d in depends]
        if step.get("destructive") is True and step.get("confirm") is not True:
            result.error(f"{where}: destructive step '{sid}' must set confirm=true")
    for sid, ds in deps.items():
        for dep in ds:
            if dep not in ids:
                result.error(f"{where}: step '{sid}' depends on unknown '{dep}'")
    indegree = {sid: len([d for d in deps.get(sid, []) if d in ids]) for sid in ids}
    ready = [sid for sid, n in indegree.items() if n == 0]
    visited = 0
    while ready:
        cur = ready.pop()
        visited += 1
        for sid, ds in deps.items():
            if cur in ds:
                indegree[sid] -= 1
                if indegree[sid] == 0:
                    ready.append(sid)
    if visited != len(ids):
        result.error(f"{where}: dependency cycle")
    result.workflows[data.get("id", str(path))] = data


def validate_tree(root: Path) -> Result:
    result = Result()
    files = sorted(root.rglob("00_manifest.json"))
    if not files:
        result.error(f"{root}: no 00_manifest.json found")
        return result
    node_schema = load_schema("node_manifest.schema.json")
    if jsonschema is None:
        result.warn("jsonschema not installed; structural schema checks skipped")
    parsed: dict[str, dict[str, Any]] = {}
    paths: dict[str, Path] = {}
    for path in files:
        rel = path.parent.relative_to(root).as_posix()
        if rel == ".":
            rel = ""
        data = load_json(path, result)
        if data is None:
            continue
        check_schema(data, node_schema, str(path), result)
        parsed[rel] = data
        paths[rel] = path
    result.manifests = parsed
    if "" not in parsed:
        result.error(f"{root}: platform root 00_manifest.json missing")
        return result
    declared_dims: set[str] = set()
    for rel, data in parsed.items():
        dims = data.get("dimensions")
        if isinstance(dims, dict):
            for ref in dims.values():
                if isinstance(ref, dict) and isinstance(ref.get("path"), str):
                    declared_dims.add((Path(rel) / ref["path"]).as_posix())
    for rel, data in parsed.items():
        check_manifest(data, paths[rel], root, parsed, result)
    for workflow, expected in result.pending_workflows:
        validate_workflow(workflow, expected, result)
    for directory in sorted(root.rglob("*")):
        if not directory.is_dir():
            continue
        rel = directory.relative_to(root).as_posix()
        if rel == ".":
            continue
        if rel in NAMESPACES or rel in declared_dims:
            continue
        parts = directory.relative_to(root).parts
        if any(part in PAYLOAD for part in parts):
            continue
        if not (directory / "00_manifest.json").exists():
            result.error(f"{directory}: missing 00_manifest.json")
    return result


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Validate platform tree and workflows")
    parser.add_argument("--root", type=Path, default=Path("."), help="platform root")
    parser.add_argument("--json", action="store_true")
    args = parser.parse_args(argv)
    root = args.root.resolve()
    result = validate_tree(root)
    summary = {
        "ok": result.ok,
        "manifests": len(result.manifests),
        "features": len(result.features),
        "workflows": len(result.workflows),
        "errors": result.errors,
        "warnings": result.warnings,
    }
    if args.json:
        print(json.dumps(summary, ensure_ascii=False, indent=2))
    else:
        for warning in result.warnings:
            print(f"WARN {warning}")
        for error in result.errors:
            print(f"ERROR {error}")
        if result.ok:
            print(f"OK manifests={summary['manifests']} features={summary['features']} workflows={summary['workflows']}")
        else:
            print(f"FAILED manifests={summary['manifests']} features={summary['features']} workflows={summary['workflows']}")
    return 0 if result.ok else 1


if __name__ == "__main__":
    sys.exit(main())
