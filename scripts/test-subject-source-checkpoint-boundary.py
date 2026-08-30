#!/usr/bin/env python3
"""Negative fixtures for the bounded Subject source checkpoint contract."""

from __future__ import annotations

import copy
import json
import subprocess
import tempfile
from pathlib import Path


def write_json(path: Path, value: dict) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(value, ensure_ascii=False, sort_keys=True, indent=2) + "\n", encoding="utf-8")


def main() -> None:
    root = Path(__file__).resolve().parent.parent
    validator = root / "scripts/verify-subject-source-checkpoint.py"
    with tempfile.TemporaryDirectory(prefix="atlas-subject-checkpoint-negative-") as directory:
        fixture = Path(directory)

        for subject in ("argocd", "rabbitmq"):
            contract_relative = f"contracts/{subject}-source-checkpoint.v1.json"
            report_relative = f"evidence/subject-checkpoints/{subject}-source-checkpoint-audit.json"
            contract = json.loads((root / contract_relative).read_text(encoding="utf-8"))
            report = json.loads((root / report_relative).read_text(encoding="utf-8"))
            mutations = {
                "source-status-promotion": lambda value: value.__setitem__("source_status", "fixed-digest-bound"),
                "release-fabrication": lambda value: value.__setitem__("release_status", "published"),
                "install-eligibility-promotion": lambda value: value.__setitem__("install_eligible", True),
                "completion-promotion": lambda value: value.__setitem__("completion_effect", "complete"),
                "artifact-digest-tamper": lambda value: value["artifacts"][0].__setitem__("digest", "sha256:" + "0" * 64),
                "same-sha-ci-failure": lambda value: value["checkpoint_verification"].__setitem__("same_sha_ci", "failure"),
                "routing-gap-erasure": lambda value: value["definitive_eval"].update({"routed_cells": 112, "routing_gaps": 0, "routing_gap_ids": []}),
                "forward-result-promotion": lambda value: value["forward_eval"].__setitem__("distribution_status", "pass"),
                "graph-status-promotion": lambda value: value["evidence_dependency"].__setitem__("distribution_status", "current-gate-passed"),
                "graph-input-gap-erasure": lambda value: value["evidence_dependency"].__setitem__("missing_required_inputs", []),
                "core-gate-fabrication": lambda value: value["evidence_dependency"].__setitem__("core_gate", "pass"),
                "public-checkout-reintroduction": lambda value: value["verification_boundary"].__setitem__("public_ci_source_checkout", "requested"),
            }
            if subject == "argocd":
                mutations["forward-staleness-erasure"] = lambda value: value["forward_eval"].__setitem__("recorded_router_digest", value["forward_eval"]["current_router_digest"])
            else:
                mutations["forward-failure-erasure"] = lambda value: value["forward_eval"].__setitem__("source_failed_case_ids", [])

            for identifier, mutate in mutations.items():
                candidate = copy.deepcopy(contract)
                mutate(candidate)
                write_json(fixture / contract_relative, candidate)
                write_json(fixture / report_relative, report)
                result = subprocess.run(
                    ["python3", str(validator), "--root", str(fixture), "--contract", contract_relative, "--report", report_relative, "--mode", "tracked"],
                    stdout=subprocess.DEVNULL,
                    stderr=subprocess.DEVNULL,
                )
                if result.returncode == 0:
                    raise SystemExit(f"negative fixture was accepted: {subject}/{identifier}")

            write_json(fixture / contract_relative, contract)
            tampered_report = copy.deepcopy(report)
            tampered_report["evidence_dependency"] = "current-gate-passed"
            write_json(fixture / report_relative, tampered_report)
            result = subprocess.run(
                ["python3", str(validator), "--root", str(fixture), "--contract", contract_relative, "--report", report_relative, "--mode", "tracked"],
                stdout=subprocess.DEVNULL,
                stderr=subprocess.DEVNULL,
            )
            if result.returncode == 0:
                raise SystemExit(f"negative fixture was accepted: {subject}/tracked-report-tamper")

    print("Subject source checkpoint negative fixtures検証済み: Argocd/RabbitMQ promotion/digest/gap/forward/public-boundary tamper rejected")


if __name__ == "__main__":
    main()
