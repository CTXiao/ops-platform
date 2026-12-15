#!/usr/bin/env python3
"""ABC switch interface inventory adapter.

Runtime contract: the Go task engine calls this script with a JSON context on
stdin and expects a JSON object on stdout. Keep vendor-specific parsing here;
do not put ABC branches into the generic engine.
"""

import json
import sys


def collect(context: dict) -> dict:
    host = context.get("ip", "unknown")
    return {
        "stage": "raw",
        "vendor": "abc",
        "host": host,
        "interfaces": [],
        "note": "Replace with ABC CLI/API adapter; parser must emit raw then filtered records.",
    }


def main() -> None:
    context = json.load(sys.stdin) if not sys.stdin.isatty() else {}
    json.dump(collect(context), sys.stdout, ensure_ascii=False)


if __name__ == "__main__":
    main()
