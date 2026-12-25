#!/usr/bin/env python3
"""Run the merge gate: go tests, vet, tree scan, consistency, frontend."""

from __future__ import annotations

import json
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[4]
CHECK = Path(__file__).resolve().parent / "consistency.py"
TREE_OUT = ROOT / "build-check.json"


def platform_version() -> str:
    try:
        return str(json.loads((ROOT / "platform.json").read_text(encoding="utf-8")).get("version") or "1.0.0")
    except (OSError, ValueError):
        return "1.0.0"


def run(label, command, cwd, optional=False):
    print("[gate] %s: %s" % (label, " ".join(command)))
    try:
        result = subprocess.run(command, cwd=str(cwd), check=False)
    except FileNotFoundError:
        if optional:
            print("[gate] %s: skipped (command missing)" % label)
            return True
        return False
    if result.returncode != 0:
        print("[gate] %s: FAILED" % label)
        return False
    return True


def main() -> int:
    checks = [
        ("go test", ["go", "test", "./..."], ROOT, False),
        ("go vet", ["go", "vet", "./..."], ROOT, False),
        (
            "tree scan",
            ["go", "run", "./core", "build", "-tree", ".", "-out", str(TREE_OUT), "-platform", platform_version()],
            ROOT,
            False,
        ),
        ("consistency", [sys.executable, str(CHECK)], ROOT.parent, False),
    ]
    try:
        failures = [label for label, command, cwd, optional in checks if not run(label, command, cwd, optional)]
    finally:
        TREE_OUT.unlink(missing_ok=True)
    frontend = ROOT / "core" / "frontend"
    if frontend.exists():
        npm = "npm.cmd" if sys.platform == "win32" else "npm"
        if not run("frontend", [npm, "run", "build"], frontend, optional=True):
            failures.append("frontend")
    if failures:
        print("[gate] failed: %s" % ", ".join(failures))
        return 1
    print("[gate] ok")
    return 0


if __name__ == "__main__":
    sys.exit(main())
