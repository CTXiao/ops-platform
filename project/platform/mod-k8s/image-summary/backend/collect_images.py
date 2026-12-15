#!/usr/bin/env python3
"""K8s image inventory for one cluster/namespace selection."""

import json
import sys


def collect(context: dict) -> dict:
    return {
        "cluster_id": context.get("cluster_id"),
        "namespaces": context.get("namespaces", []),
        "images": [],
        "note": "Use kubeconfig from controlled credential store; never log tokens.",
    }


def main() -> None:
    context = json.load(sys.stdin) if not sys.stdin.isatty() else {}
    json.dump(collect(context), sys.stdout, ensure_ascii=False)


if __name__ == "__main__":
    main()
