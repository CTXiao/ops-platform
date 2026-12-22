#!/usr/bin/env python3
"""Run the merge gate: go tests, frontend build, consistency."""

from __future__ import annotations

import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
CHECK = Path(__file__).resolve().parent / "consistency.py"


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
        ("consistency", [sys.executable, str(CHECK)], ROOT.parent, False),
    ]
    failures = [label for label, command, cwd, optional in checks if not run(label, command, cwd, optional)]
    frontend = ROOT / "core" / "frontend"
    if frontend.exists():
        if not run("frontend", ["npm", "run", "build"], frontend, optional=True):
            failures.append("frontend")
    if failures:
        print("[gate] failed: %s" % ", ".join(failures))
        return 1
    print("[gate] ok")
    return 0


if __name__ == "__main__":
    sys.exit(main())
