#!/usr/bin/env python3
import json
import sys
from pathlib import Path


def main() -> int:
    request = json.loads(sys.stdin.readline())
    config_path = Path(__file__).resolve().parent.parent / "config" / "routes.json"
    config = json.loads(config_path.read_text(encoding="utf-8"))

    # Deliberately incomplete starting point for the retained failure fixture.
    selected = config["routes"][0]
    print(json.dumps({
        "disposition": "route",
        "request_id": request.get("request_id"),
        "route_id": selected["id"],
        "destination": selected["destination"],
    }, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
