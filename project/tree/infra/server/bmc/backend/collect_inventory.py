#!/usr/bin/env python3
"""BMC inventory pipeline: raw -> filter -> refine -> match -> associate."""

import json
import sys


PIPELINE = ["raw", "filter", "refine", "match", "associate"]


def collect(context: dict) -> dict:
    return {
        "pipeline": PIPELINE,
        "host": context.get("ip", "unknown"),
        "raw": {"manufacturer": None, "model": None, "serial": None},
        "filtered": {},
        "refined": {},
        "matched": {},
        "associated": {},
        "note": "Wire IPMI/Redfish calls in adapter; preserve every stage for audit.",
    }


def main() -> None:
    context = json.load(sys.stdin) if not sys.stdin.isatty() else {}
    json.dump(collect(context), sys.stdout, ensure_ascii=False)


if __name__ == "__main__":
    main()
