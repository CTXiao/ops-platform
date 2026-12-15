#!/usr/bin/env python3
"""MySQL multi-instance inventory adapter.

One node can host many MySQL instances. Always key by instance_id and
connection tuple; never assume a single local instance.
"""

import json
import sys


def collect(context: dict) -> dict:
    return {
        "instances": [],
        "note": "Discover instances from asset inventory; emit one record per instance_id.",
        "standard_fields": ["asset_id", "ip", "port", "instance_id", "version"],
    }


def main() -> None:
    context = json.load(sys.stdin) if not sys.stdin.isatty() else {}
    json.dump(collect(context), sys.stdout, ensure_ascii=False)


if __name__ == "__main__":
    main()
