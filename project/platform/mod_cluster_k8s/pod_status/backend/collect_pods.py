#!/usr/bin/env python3
"""K8s Pod status adapter; one record per Pod."""

import json
import sys


def collect(context: dict) -> dict:
    return {
        "cluster_id": context.get("cluster_id"),
        "namespace": context.get("namespace"),
        "pods": [],
        "note": "Emit phase, readiness, restarts, node, owner, and last event.",
    }


def main() -> None:
    context = json.load(sys.stdin) if not sys.stdin.isatty() else {}
    json.dump(collect(context), sys.stdout, ensure_ascii=False)


if __name__ == "__main__":
    main()
