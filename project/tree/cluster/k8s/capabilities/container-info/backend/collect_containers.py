#!/usr/bin/env python3
"""K8s container detail adapter."""

import json
import sys


def collect(context: dict) -> dict:
    return {
        "cluster_id": context.get("cluster_id"),
        "namespace": context.get("namespace"),
        "pod": context.get("pod"),
        "containers": [],
        "note": "Include image, resources, mounts, restarts, state, last termination.",
    }


def main() -> None:
    context = json.load(sys.stdin) if not sys.stdin.isatty() else {}
    json.dump(collect(context), sys.stdout, ensure_ascii=False)


if __name__ == "__main__":
    main()
