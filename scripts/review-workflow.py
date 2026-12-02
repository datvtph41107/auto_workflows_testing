#!/usr/bin/env python3
"""Review a GUI export against a tracked, credential-free lab workflow."""
import argparse
import difflib
import json
from pathlib import Path


def definition(data):
    if not isinstance(data, dict):
        raise ValueError("Expected one workflow object")
    required = {"name", "nodes", "connections", "settings"}
    metadata = {"id", "versionId", "activeVersionId", "meta", "active", "pinData",
                "tags", "nodeGroups", "staticData"}
    if not required <= data.keys():
        raise ValueError("Missing required workflow fields")
    unknown = data.keys() - required - metadata
    if unknown:
        raise ValueError(f"Review additional fields manually: {sorted(unknown)}")
    if not isinstance(data["nodes"], list) or not data["nodes"]:
        raise ValueError("Expected non-empty nodes")
    if any(n.get("credentials") for n in data["nodes"]):
        raise ValueError("Credential-bearing workflow needs manual review")
    if any(data.get(k) for k in ("pinData", "staticData", "tags")):
        raise ValueError("Non-empty pinData/staticData/tags need manual review")
    result = {k: data[k] for k in ("name", "nodes", "connections", "settings")}
    if data.get("nodeGroups"):
        result["nodeGroups"] = data["nodeGroups"]
    result["active"] = False
    return result


def formatted(data):
    return json.dumps(data, indent=2, sort_keys=True, ensure_ascii=False) + "\n"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("export", type=Path)
    parser.add_argument("baseline", type=Path)
    args = parser.parse_args()
    try:
        current = definition(json.loads(args.export.read_text(encoding="utf-8")))
        baseline = definition(json.loads(args.baseline.read_text(encoding="utf-8")))
    except (OSError, ValueError, AttributeError, TypeError) as exc:
        parser.error(str(exc))
    before, after = formatted(baseline), formatted(current)
    if before == after:
        print("No definition changes (instance metadata excluded).")
        return
    print("".join(difflib.unified_diff(before.splitlines(True), after.splitlines(True),
                                     fromfile=str(args.baseline), tofile=str(args.export))), end="")
    print("Review changes locally. Neither file was modified.")
    print("Hardcoded secrets are not automatically detected; do not commit raw exports.")


if __name__ == "__main__":
    main()
