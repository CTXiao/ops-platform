#!/usr/bin/env python3
"""Block storage order status adapter."""

import json
import sys


def collect(context: dict) -> dict:
    return {
        "order_id": context.get("order_id"),
        "status": None,
        "workflow_instance": None,
        "services": [],
        "pods": [],
        "note": "Query order DB and business API through controlled connections.",
    }


def main() -> None:
    context = json.load(sys.stdin) if not sys.stdin.isatty() else {}
    json.dump(collect(context), sys.stdout, ensure_ascii=False)


if __name__ == "__main__":
    main()
