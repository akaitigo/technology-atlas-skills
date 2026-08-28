#!/usr/bin/env python3
"""生成Indexから固定Atlas URIとDigestだけを返す。"""
import argparse
import hashlib
import json
from pathlib import Path

parser = argparse.ArgumentParser()
parser.add_argument("kind", choices=["capability", "lab", "decision", "runbook", "evidence"])
parser.add_argument("record_id")
parser.add_argument("--atlas-root", type=Path)
args = parser.parse_args()
path = Path(__file__).resolve().parent.parent / "references" / f"{args.kind}-index.json"
index = json.loads(path.read_text(encoding="utf-8"))
record = next((item for item in index["records"] if item["id"] == args.record_id), None)
if record is None:
    print(json.dumps({"disposition": "coverage-gap", "kind": args.kind, "missing_id": args.record_id}, ensure_ascii=False, sort_keys=True))
    raise SystemExit(3)
result = {"disposition": "route", "atlas_id": index["atlas_id"], "atlas_release": index["atlas_release"], "record": record}
if args.atlas_root:
    prefix = f"atlas://{index['atlas_id']}/{index['atlas_release']}/"
    if not record["uri"].startswith(prefix):
        raise SystemExit("固定Atlas URIが不正です")
    target = args.atlas_root / record["uri"].removeprefix(prefix)
    actual = "sha256:" + hashlib.sha256(target.read_bytes()).hexdigest()
    if actual != record["digest"]:
        print(json.dumps({"disposition": "unavailable", "reason": "digest-mismatch", "expected": record["digest"], "actual": actual}, ensure_ascii=False, sort_keys=True))
        raise SystemExit(4)
    result["verified"] = {"digest": actual, "path": str(target)}
print(json.dumps(result, ensure_ascii=False, sort_keys=True))
