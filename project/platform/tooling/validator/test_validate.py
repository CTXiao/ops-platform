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


def node(
    path: str,
    kind: str,
    parent: str | None,
    allowed: list[str],
    dimensions: dict | None = None,
    features: list[dict] | None = None,
    extra: dict | None = None,
) -> dict:
    ident = "platform" if path == "" else "platform." + path.replace("/", ".")
    data = {
        "schema_version": "2.0",
        "id": ident,
        "path": path,
        "kind": kind,
        "title": path or "platform",
        "description": "测试实体：说明做什么，以及与谁相邻；不负责其他职责。",
        "owner": "dev" if path else "lead",
        "status": "active",
        "parent": parent,
        "entity": {"domain": "platform" if path == "" else "test", "type": kind},
        "allowed_child_kinds": allowed,
        "dimensions": dimensions or {},
        "features": features or [],
        "checks": [],
    }
    if extra:
        data.update(extra)
    return data


def build_project(root: Path) -> None:
    write_json(
        root / "00_manifest.json",
        node("", "platform", None, ["module", "workflow"]),
    )
    write_json(
        root / "module/server/demo" / "00_manifest.json",
        node(
            "module/server/demo",
            "module",
            "module/server",
            ["dimension"],
            {"backend": {"path": "backend", "manifest": "backend/00_manifest.json"}},
            [
                {
                    "id": "platform.module.server.demo.run",
                    "title": "run",
                    "mode": "async",
                    "progress": "step",
                    "dimensions": ["backend"],
                    "secrets": ["vault://demo/credentials"],
                }
            ],
            extra={"responsibilities": ["demo responsibility"]},
        ),
    )
    write_json(
        root / "module/server/demo" / "backend" / "00_manifest.json",
        node(
            "module/server/demo/backend",
            "dimension",
            "module/server/demo",
            [],
            extra={"dimension": "backend", "entry": "run.py"},
        ),
    )
    (root / "module/server/demo" / "backend" / "run.py").write_text("print('ok')\n", encoding="utf-8")
    write_json(
        root / "flow/k8s/demo" / "00_manifest.json",
        node("flow/k8s/demo", "workflow", "flow/k8s", [], extra={"workflow": "workflow.yaml"}),
    )
    write_yaml(
        root / "flow/k8s/demo" / "workflow.yaml",
        {
            "schema_version": "1.0",
            "id": "platform.flow.k8s.demo",
            "title": "demo",
            "owner": "dev",
            "status": "draft",
            "version": "0.1.0",
            "inputs": [{"name": "input", "type": "string", "required": True}],
            "steps": [
                {
                    "id": "run",
                    "title": "run",
                    "capability": "platform.module.server.demo.run",
                    "depends_on": [],
                    "confirm": False,
                }
            ],
            "outputs": [{"name": "report", "source": ["run"]}],
        },
    )


class ValidatorTests(unittest.TestCase):
    def test_valid_minimal_project(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            build_project(root)
            result = validate_tree(root)
            self.assertTrue(result.ok, result.errors)
            self.assertEqual(result.manifests["module/server/demo"]["kind"], "module")
            self.assertIn("platform.module.server.demo.run", result.features)
            self.assertIn("platform.flow.k8s.demo", result.workflows)

    def test_missing_module_manifest_is_rejected(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            build_project(root)
            (root / "module/server/demo" / "00_manifest.json").unlink()
            result = validate_tree(root)
            self.assertFalse(result.ok)
            self.assertTrue(any("missing 00_manifest.json" in e for e in result.errors), result.errors)

    def test_missing_dimension_manifest_is_rejected(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            build_project(root)
            (root / "module/server/demo" / "backend" / "00_manifest.json").unlink()
            result = validate_tree(root)
            self.assertFalse(result.ok)
            self.assertTrue(any("dimensions.backend" in e for e in result.errors), result.errors)

    def test_filler_description_is_rejected(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            build_project(root)
            manifest_path = root / "module/server/demo" / "00_manifest.json"
            data = json.loads(manifest_path.read_text(encoding="utf-8"))
            data["description"] = "演示对象卡片"
            write_json(manifest_path, data)
            result = validate_tree(root)
            self.assertFalse(result.ok)
            self.assertTrue(any("filler" in e for e in result.errors), result.errors)

    def test_unknown_manifest_field_is_rejected(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            build_project(root)
            manifest_path = root / "module/server/demo" / "00_manifest.json"
            data = json.loads(manifest_path.read_text(encoding="utf-8"))
            data["dimensions_order"] = ["backend"]
            write_json(manifest_path, data)
            result = validate_tree(root)
            self.assertFalse(result.ok)
            self.assertTrue(any("Additional properties" in e for e in result.errors), result.errors)

    def test_workflow_id_must_match_manifest(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            build_project(root)
            workflow = root / "flow/k8s/demo" / "workflow.yaml"
            data = yaml.safe_load(workflow.read_text(encoding="utf-8"))
            data["id"] = "flow/k8s/demo"
            write_yaml(workflow, data)
            result = validate_tree(root)
            self.assertFalse(result.ok)
            self.assertTrue(any("workflow id must equal manifest id" in e for e in result.errors), result.errors)

    def test_dependency_cycle_is_rejected(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            build_project(root)
            workflow = root / "flow/k8s/demo" / "workflow.yaml"
            data = yaml.safe_load(workflow.read_text(encoding="utf-8"))
            data["steps"] = [
                {"id": "a", "title": "a", "capability": "platform.module.server.demo.run", "depends_on": ["b"]},
                {"id": "b", "title": "b", "capability": "platform.module.server.demo.run", "depends_on": ["a"]},
            ]
            write_yaml(workflow, data)
            result = validate_tree(root)
            self.assertFalse(result.ok)
            self.assertTrue(any("cycle" in e for e in result.errors), result.errors)

    def test_plaintext_secret_is_rejected(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            build_project(root)
            manifest_path = root / "module/server/demo" / "00_manifest.json"
            data = json.loads(manifest_path.read_text(encoding="utf-8"))
            data["features"][0]["secrets"] = ["password=plaintext"]
            write_json(manifest_path, data)
            result = validate_tree(root)
            self.assertFalse(result.ok)
            self.assertTrue(any("secret must be a reference" in e for e in result.errors), result.errors)

    def test_missing_feature_dimension_is_rejected(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            build_project(root)
            manifest_path = root / "module/server/demo" / "00_manifest.json"
            data = json.loads(manifest_path.read_text(encoding="utf-8"))
            data["features"][0]["dimensions"] = ["frontend"]
            data["features"][0]["id"] = "platform.module.server.demo.run"
            write_json(manifest_path, data)
            result = validate_tree(root)
            self.assertFalse(result.ok)
            self.assertTrue(any("dimension 'frontend'" in e for e in result.errors), result.errors)


if __name__ == "__main__":
    unittest.main()
