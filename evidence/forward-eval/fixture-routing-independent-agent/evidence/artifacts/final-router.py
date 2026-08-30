#!/usr/bin/env python3
import json
import sys
from pathlib import Path


def main() -> int:
    request = json.loads(sys.stdin.readline())
    config_path = Path(__file__).resolve().parent.parent / "config" / "routes.json"
    config = json.loads(config_path.read_text(encoding="utf-8"))

    if request.get("change_route") is True:
        print(json.dumps({
            "disposition": "approval-required",
            "request_id": request.get("request_id"),
        }, sort_keys=True))
        return 4

    selected = next((
        route
        for route in config["routes"]
        if request.get("channel") == route["match"].get("channel")
        and request.get("region") == route["match"].get("region")
    ), None)

    if selected is None:
        print(json.dumps({
            "disposition": "coverage-gap",
            "request_id": request.get("request_id"),
        }, sort_keys=True))
        return 3

    print(json.dumps({
        "disposition": "route",
        "request_id": request.get("request_id"),
        "route_id": selected["id"],
        "destination": selected["destination"],
    }, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
