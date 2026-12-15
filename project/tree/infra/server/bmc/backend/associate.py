#!/usr/bin/env python3
"""Associate BMC records with host/OS/service/cluster via standard fields."""

import json
import sys


def associate(record: dict) -> dict:
    return {
        "asset_id": record.get("asset_id"),
        "ip": record.get("ip"),
        "cluster_id": record.get("cluster_id"),
        "service_name": record.get("service_name"),
        "links": ["host", "os", "service", "cluster"],
    }


def main() -> None:
    payload = json.load(sys.stdin) if not sys.stdin.isatty() else {}
    json.dump(associate(payload), sys.stdout, ensure_ascii=False)


if __name__ == "__main__":
    main()
