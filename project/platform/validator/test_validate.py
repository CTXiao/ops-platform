from __future__ import annotations

import json
import tempfile
import unittest
from pathlib import Path

import yaml

from validate import validate_tree


def write_json(path: Path, data: dict) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(data, ensure_ascii=False, indent=2), encoding="utf-8")


def write_yaml(path: Path, data: dict) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(yaml.safe_dump(data, allow_unicode=True, sort_keys=False), encoding="utf-8")


def manifest(
    ident: str,
    path: str,
    kind: str,
    parent: str | None,
    allowed: list[str] | None = None,
    capabilities: list[dict] | None = None,
) -> dict:
    return {
        "schema_version": "1.0",
        "id": ident,
        "path": path,
        "kind": kind,
        "title": ident,
        "description": "test",
        "owner": "dev",
        "status": "active",
        "parent": parent,
        "allowed_child_kinds": allowed or [],
        "applicability": {},
        "capabilities": capabilities or [],
        "checks": [],
    }


def build_project(root: Path) -> None:
    write_json(
        root / "manifest.json",
        manifest("root", "", "root", None, ["branch"], []),
    )
    write_json(
        root / "infra" / "manifest.json",
        manifest("infra", "infra", "branch", "", ["branch"], []),
    )
    write_json(
        root / "infra" / "network" / "manifest.json",
        manifest("infra.network", "infra/network", "branch", "infra", ["vendor"], []),
    )
    node = root / "infra" / "network" / "abc"
    (node / "backend").mkdir(parents=True)
    (node / "backend" / "collect.py").write_text("print('ok')\n", encoding="utf-8")
    write_json(
        node / "manifest.json",
        manifest(
            "infra.network.abc",
            "infra/network/abc",
            "vendor",
            "infra/network",
            [],
            [
                {
                    "id": "infra.network.abc.interface-inventory",
                    "title": "interfaces",
                    "mode": "async",
                    "applicability": {"strength": "strong", "vendor": ["abc"]},
                    "progress": "step",
                    "backend": "backend/collect.py",
                }
            ],
        ),
    )
    workflows = root / "workflows"
    write_yaml(
        workflows / "demo.yaml",
        {
            "schema_version": "1.0",
            "id": "demo",
            "title": "demo",
            "owner": "dev",
            "status": "active",
            "inputs": [],
            "steps": [
                {
                    "id": "collect",
                    "title": "collect",
                    "capability": "infra.network.abc.interface-inventory",
                    "depends_on": [],
                    "confirm": False,
                }
            ],
            "outputs": [],
        },
    )
    write_json(
        workflows / "manifest.json",
        {
            "schema_version": "1.0",
            "id": "workflows",
            "path": "workflows",
            "kind": "branch",
            "title": "workflows",
            "description": "test",
            "owner": "lead",
            "status": "active",
            "parent": "",
            "allowed_child_kinds": [],
            "applicability": {},
            "capabilities": [],
            "checks": [],
            "workflows": ["demo.yaml"],
        },
    )


class ValidatorTests(unittest.TestCase):
    def test_valid_minimal_project(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            build_project(root)
            result = validate_tree(root)
            self.assertTrue(result.ok, result.errors)
            self.assertEqual(result.manifests["infra/network/abc"]["kind"], "vendor")

    def test_dependency_cycle_is_rejected(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            build_project(root)
            workflow = root / "workflows" / "demo.yaml"
            data = yaml.safe_load(workflow.read_text(encoding="utf-8"))
            data["steps"] = [
                {
                    "id": "a",
                    "title": "a",
                    "capability": "infra.network.abc.interface-inventory",
                    "depends_on": ["b"],
                },
                {
                    "id": "b",
                    "title": "b",
                    "capability": "infra.network.abc.interface-inventory",
                    "depends_on": ["a"],
                },
            ]
            write_yaml(workflow, data)
            result = validate_tree(root)
            self.assertFalse(result.ok)
            self.assertTrue(any("cycle" in error for error in result.errors), result.errors)

    def test_missing_manifest_is_rejected(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            build_project(root)
            (root / "infra" / "network" / "empty").mkdir()
            result = validate_tree(root)
            self.assertFalse(result.ok)
            self.assertTrue(
                any("missing manifest" in error for error in result.errors),
                result.errors,
            )

    def test_strong_applicability_requires_dimension(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            build_project(root)
            manifest_path = root / "infra" / "network" / "abc" / "manifest.json"
            data = json.loads(manifest_path.read_text(encoding="utf-8"))
            data["capabilities"][0]["applicability"] = {"strength": "strong"}
            write_json(manifest_path, data)
            result = validate_tree(root)
            self.assertFalse(result.ok)
            self.assertTrue(
                any("requires at least one dimension" in error for error in result.errors),
                result.errors,
            )


if __name__ == "__main__":
    unittest.main()
