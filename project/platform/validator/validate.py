#!/usr/bin/env python3
"""Validate the V4 tree manifests and workflows.

The validator is intentionally dependency-light: Python 3.10+ and PyYAML.
It is a development/CI gate, not a runtime dependency of the Go binary.
"""

from __future__ import annotations

import argparse
import json
import sys
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any

import yaml


STATUSES = {"draft", "active", "frozen", "archived"}
OWNERS = {"lead", "dev", "review", "release", "human"}
KINDS = {"root", "branch", "vendor", "object", "capability", "support", "runtime"}
MODES = {"sync", "async", "schedule", "event", "workflow", "interactive", "stream"}
PROGRESS_LEVELS = {"module", "task", "step"}
PAYLOAD_DIRS = {
    "backend",
    "frontend",
    "db",
    "rules",
    "commands",
    "schema",
    "schemas",
    "cmd",
    "internal",
    "src",
    "node_modules",
    "dist",
    "__pycache__",
}
CONTAINER_DIRS = {"capabilities"}
APPLICABILITY_DIMS = {
    "vendor",
    "os_family",
    "os_distro",
    "version_range",
    "service_type",
    "cluster_type",
    "k8s_version_range",
}
MANIFEST_REQUIRED = {
    "schema_version",
    "id",
    "path",
    "kind",
    "title",
    "description",
    "owner",
    "status",
    "parent",
    "allowed_child_kinds",
    "capabilities",
}
CAPABILITY_REQUIRED = {"id", "title", "mode", "applicability", "progress"}


@dataclass
class Result:
    errors: list[str] = field(default_factory=list)
    warnings: list[str] = field(default_factory=list)
    manifests: dict[str, dict[str, Any]] = field(default_factory=dict)
    capabilities: dict[str, dict[str, Any]] = field(default_factory=dict)
    workflows: dict[str, dict[str, Any]] = field(default_factory=dict)

    def error(self, message: str) -> None:
        self.errors.append(message)

    def warn(self, message: str) -> None:
        self.warnings.append(message)

    @property
    def ok(self) -> bool:
        return not self.errors


def load_json(path: Path, result: Result) -> dict[str, Any] | None:
    try:
        with path.open("r", encoding="utf-8") as handle:
            data = json.load(handle)
    except Exception as exc:  # noqa: BLE001 - report path and parser detail
        result.error(f"{path}: invalid JSON: {exc}")
        return None
    if not isinstance(data, dict):
        result.error(f"{path}: top-level JSON value must be an object")
        return None
    return data


def load_yaml(path: Path, result: Result) -> dict[str, Any] | None:
    try:
        with path.open("r", encoding="utf-8") as handle:
            data = yaml.safe_load(handle)
    except Exception as exc:  # noqa: BLE001 - report path and parser detail
        result.error(f"{path}: invalid YAML: {exc}")
        return None
    if not isinstance(data, dict):
        result.error(f"{path}: top-level YAML value must be an object")
        return None
    return data


def require(data: dict[str, Any], keys: set[str], where: str, result: Result) -> None:
    for key in sorted(keys):
        if key not in data:
            result.error(f"{where}: missing required field '{key}'")


def ensure_str(data: dict[str, Any], key: str, where: str, result: Result) -> str | None:
    value = data.get(key)
    if not isinstance(value, str) or not value.strip():
        result.error(f"{where}: '{key}' must be a non-empty string")
        return None
    return value


def resolve_payload(base: Path, rel: str, where: str, result: Result) -> Path | None:
    if not isinstance(rel, str) or not rel.strip():
        result.error(f"{where}: payload path must be a non-empty string")
        return None
    candidate = (base / rel).resolve()
    try:
        candidate.relative_to(base.resolve())
    except ValueError:
        result.error(f"{where}: payload path escapes node directory: {rel}")
        return None
    if not candidate.exists():
        result.error(f"{where}: referenced file does not exist: {rel}")
        return None
    return candidate


def check_applicability(value: Any, where: str, result: Result) -> None:
    if not isinstance(value, dict):
        result.error(f"{where}: applicability must be an object")
        return
    strength = value.get("strength")
    if strength not in {"weak", "strong"}:
        result.error(f"{where}: applicability.strength must be weak or strong")
        return
    if strength == "strong":
        dimensions = [
            key
            for key in APPLICABILITY_DIMS
            if isinstance(value.get(key), list) and value.get(key)
        ]
        if not dimensions:
            result.error(f"{where}: strong applicability requires at least one dimension")


def check_capability(
    capability: dict[str, Any],
    manifest: dict[str, Any],
    manifest_path: Path,
    tree_root: Path,
    project_root: Path,
    result: Result,
) -> None:
    where = f"{manifest_path} capabilities[{capability.get('id', '?')}]"
    require(capability, CAPABILITY_REQUIRED, where, result)
    cap_id = ensure_str(capability, "id", where, result)
    ensure_str(capability, "title", where, result)
    mode = capability.get("mode")
    if mode not in MODES:
        result.error(f"{where}: invalid mode '{mode}'")
    progress = capability.get("progress")
    if progress not in PROGRESS_LEVELS:
        result.error(f"{where}: invalid progress '{progress}'")
    check_applicability(capability.get("applicability"), where, result)
    if "requires_confirmation" in capability and not isinstance(
        capability["requires_confirmation"], bool
    ):
        result.error(f"{where}: requires_confirmation must be boolean")
    if mode == "interactive" and capability.get("requires_confirmation") is not True:
        result.warn(f"{where}: interactive capability should set requires_confirmation=true")

    base = manifest_path.parent
    if "backend" in capability:
        resolve_payload(base, capability["backend"], where, result)
    if "ui" in capability:
        resolve_payload(base, capability["ui"], where, result)
    for key in ("commands", "rules", "storage"):
        refs = capability.get(key, [])
        if refs is None:
            continue
        if not isinstance(refs, list):
            result.error(f"{where}: {key} must be an array")
            continue
        for ref in refs:
            resolve_payload(base, ref, where, result)
    workflow = capability.get("workflow")
    if workflow:
        candidate = (project_root / workflow).resolve()
        if not candidate.exists():
            result.error(f"{where}: workflow does not exist: {workflow}")

    if cap_id:
        if cap_id in result.capabilities:
            result.error(f"{where}: duplicate capability id '{cap_id}'")
        else:
            result.capabilities[cap_id] = capability


def validate_manifests(tree_root: Path, project_root: Path, result: Result) -> None:
    if not tree_root.exists():
        result.error(f"{tree_root}: tree root does not exist")
        return

    manifest_files = sorted(tree_root.rglob("manifest.json"))
    if not manifest_files:
        result.error(f"{tree_root}: no manifest.json found")
        return

    parsed: dict[str, dict[str, Any]] = {}
    paths: dict[str, Path] = {}
    for path in manifest_files:
        rel_dir = path.parent.relative_to(tree_root).as_posix()
        if rel_dir == ".":
            rel_dir = ""
        data = load_json(path, result)
        if data is None:
            continue
        where = str(path)
        require(data, MANIFEST_REQUIRED, where, result)
        expected_id = "root" if rel_dir == "" else rel_dir.replace("/", ".")
        if data.get("id") != expected_id:
            result.error(f"{where}: id must be '{expected_id}'")
        if data.get("path") != rel_dir:
            result.error(f"{where}: path must be '{rel_dir}'")
        kind = data.get("kind")
        if kind not in KINDS:
            result.error(f"{where}: invalid kind '{kind}'")
        if rel_dir == "" and kind != "root":
            result.error(f"{where}: root manifest must use kind=root")
        if rel_dir != "" and kind == "root":
            result.error(f"{where}: only tree root may use kind=root")
        owner = data.get("owner")
        if owner not in OWNERS:
            result.error(f"{where}: invalid owner '{owner}'")
        status = data.get("status")
        if status not in STATUSES:
            result.error(f"{where}: invalid status '{status}'")
        allowed = data.get("allowed_child_kinds")
        if not isinstance(allowed, list):
            result.error(f"{where}: allowed_child_kinds must be an array")
        parsed[rel_dir] = data
        paths[rel_dir] = path

    result.manifests = parsed

    # Every node directory must have a manifest; payload and container dirs are exempt.
    for directory in sorted(tree_root.rglob("*")):
        if not directory.is_dir():
            continue
        rel_parts = directory.relative_to(tree_root).parts
        if any(part in PAYLOAD_DIRS for part in rel_parts):
            continue
        if directory.name in CONTAINER_DIRS:
            continue
        if directory == tree_root:
            continue
        rel_dir = directory.relative_to(tree_root).as_posix()
        if rel_dir not in parsed:
            result.error(f"{directory}: missing manifest.json for tree node '{rel_dir}'")

    if "" not in parsed:
        result.error(f"{tree_root}: root manifest.json is missing")
        return

    for rel_dir, data in parsed.items():
        where = str(paths[rel_dir])
        parent = data.get("parent")
        if rel_dir == "":
            if parent is not None:
                result.error(f"{where}: root parent must be null")
            continue
        if not isinstance(parent, str):
            result.error(f"{where}: non-root parent must be a path string")
            continue
        if parent not in parsed:
            result.error(f"{where}: parent '{parent}' has no manifest")
            continue
        parent_allowed = parsed[parent].get("allowed_child_kinds", [])
        kind = data.get("kind")
        if isinstance(parent_allowed, list) and kind not in parent_allowed:
            result.error(
                f"{where}: kind '{kind}' is not allowed under parent '{parent}' "
                f"(allowed: {parent_allowed})"
            )

    for rel_dir, data in parsed.items():
        where = str(paths[rel_dir])
        capabilities = data.get("capabilities")
        if not isinstance(capabilities, list):
            result.error(f"{where}: capabilities must be an array")
            continue
        for capability in capabilities:
            if not isinstance(capability, dict):
                result.error(f"{where}: capability entries must be objects")
                continue
            check_capability(
                capability, data, paths[rel_dir], tree_root, project_root, result
            )


def validate_workflow(path: Path, known_capabilities: dict[str, Any], result: Result) -> None:
    data = load_yaml(path, result)
    if data is None:
        return
    where = str(path)
    required = {"schema_version", "id", "title", "owner", "status", "inputs", "steps", "outputs"}
    require(data, required, where, result)
    ensure_str(data, "id", where, result)
    ensure_str(data, "title", where, result)
    if data.get("owner") not in OWNERS:
        result.error(f"{where}: invalid owner '{data.get('owner')}'")
    if data.get("status") not in STATUSES:
        result.error(f"{where}: invalid status '{data.get('status')}'")
    if data.get("schema_version") != "1.0":
        result.error(f"{where}: schema_version must be 1.0")
    if not isinstance(data.get("inputs"), list):
        result.error(f"{where}: inputs must be an array")
    if not isinstance(data.get("outputs"), list):
        result.error(f"{where}: outputs must be an array")

    steps = data.get("steps")
    if not isinstance(steps, list) or not steps:
        result.error(f"{where}: steps must be a non-empty array")
        return

    step_ids: set[str] = set()
    deps: dict[str, list[str]] = {}
    for step in steps:
        if not isinstance(step, dict):
            result.error(f"{where}: step entries must be objects")
            continue
        sid = ensure_str(step, "id", where, result)
        ensure_str(step, "title", where, result)
        if not sid:
            continue
        if sid in step_ids:
            result.error(f"{where}: duplicate step id '{sid}'")
        step_ids.add(sid)
        capability_id = step.get("capability")
        if capability_id not in known_capabilities:
            result.error(f"{where}: unknown capability '{capability_id}' in step '{sid}'")
        mode = step.get("mode")
        if mode is not None and mode not in MODES:
            result.error(f"{where}: invalid mode '{mode}' in step '{sid}'")
        depends = step.get("depends_on", [])
        if not isinstance(depends, list):
            result.error(f"{where}: depends_on must be an array in step '{sid}'")
            depends = []
        deps[sid] = [str(dep) for dep in depends]
        if step.get("destructive") is True and step.get("confirm") is not True:
            result.error(f"{where}: destructive step '{sid}' must set confirm=true")
        if "confirm" in step and not isinstance(step["confirm"], bool):
            result.error(f"{where}: confirm must be boolean in step '{sid}'")
        if "destructive" in step and not isinstance(step["destructive"], bool):
            result.error(f"{where}: destructive must be boolean in step '{sid}'")

    for sid, dependencies in deps.items():
        for dependency in dependencies:
            if dependency not in step_ids:
                result.error(f"{where}: step '{sid}' depends on unknown step '{dependency}'")

    # Kahn cycle check.
    indegree = {sid: len([dep for dep in deps.get(sid, []) if dep in step_ids]) for sid in step_ids}
    ready = [sid for sid, degree in indegree.items() if degree == 0]
    visited = 0
    while ready:
        current = ready.pop()
        visited += 1
        for sid, dependencies in deps.items():
            if current in dependencies:
                indegree[sid] -= 1
                if indegree[sid] == 0:
                    ready.append(sid)
    if visited != len(step_ids):
        result.error(f"{where}: workflow contains a dependency cycle")

    if isinstance(data.get("id"), str):
        result.workflows[data["id"]] = data


def validate_workflows(project_root: Path, result: Result) -> None:
    workflow_root = project_root / "workflows"
    catalog_path = workflow_root / "manifest.json"
    if not catalog_path.exists():
        result.error(f"{catalog_path}: workflow catalog is missing")
        return
    catalog = load_json(catalog_path, result)
    if catalog is None:
        return
    workflows = catalog.get("workflows")
    if not isinstance(workflows, list) or not workflows:
        result.error(f"{catalog_path}: workflows must be a non-empty array")
        return
    listed: set[str] = set()
    for rel in workflows:
        if not isinstance(rel, str):
            result.error(f"{catalog_path}: workflow entries must be strings")
            continue
        path = (workflow_root / rel).resolve()
        try:
            path.relative_to(workflow_root.resolve())
        except ValueError:
            result.error(f"{catalog_path}: workflow escapes workflows/: {rel}")
            continue
        if not path.exists():
            result.error(f"{catalog_path}: listed workflow does not exist: {rel}")
            continue
        listed.add(rel)
        validate_workflow(path, result.capabilities, result)

    for path in sorted(workflow_root.glob("*.yaml")):
        if path.name not in listed:
            result.warn(f"{path}: workflow file is not listed in workflows/manifest.json")


def validate_tree(project_root: Path) -> Result:
    result = Result()
    validate_manifests(project_root, project_root, result)
    validate_workflows(project_root, result)
    return result


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Validate V4 tree manifests and workflows")
    parser.add_argument("--root", type=Path, default=Path("."), help="project tree root containing manifest.json and workflows/")
    parser.add_argument("--json", action="store_true", help="emit a JSON summary")
    args = parser.parse_args(argv)
    root = args.root.resolve()
    result = validate_tree(root)
    summary = {
        "ok": result.ok,
        "manifests": len(result.manifests),
        "capabilities": len(result.capabilities),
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
            print(
                f"OK manifests={summary['manifests']} "
                f"capabilities={summary['capabilities']} workflows={summary['workflows']}"
            )
        else:
            print(
                f"FAILED manifests={summary['manifests']} "
                f"capabilities={summary['capabilities']} workflows={summary['workflows']}"
            )
    return 0 if result.ok else 1


if __name__ == "__main__":
    sys.exit(main())
