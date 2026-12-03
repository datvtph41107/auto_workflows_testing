#!/usr/bin/env python3
"""Import one new, unpublished lab workflow using the local n8n Server CLI."""
import argparse
import json
import subprocess
from pathlib import Path
from runtime import require_ready, RuntimeProbeError


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("file", type=Path)
    parser.add_argument("--name", help="Override the name of the new copy")
    args = parser.parse_args()

    try:
        workflow = json.loads(args.file.read_text(encoding="utf-8"))
    except (OSError, ValueError) as exc:
        parser.error(str(exc))

    if not isinstance(workflow, dict):
        parser.error("Expected one workflow JSON object")
    if "id" in workflow or "versionId" in workflow or "activeVersionId" in workflow:
        parser.error("Remove instance workflow/version IDs before importing a new copy")
    if workflow.get("active", False) is not False:
        parser.error("Only unpublished workflow definitions are allowed")
    if not isinstance(workflow.get("nodes"), list) or not workflow["nodes"]:
        parser.error("Workflow must contain nodes")
    if not isinstance(workflow.get("connections"), dict):
        parser.error("Workflow must contain connections")
    if args.name is not None:
        workflow["name"] = args.name
    if not isinstance(workflow.get("name"), str) or not workflow["name"].strip():
        parser.error("Workflow name is required")

    workflow["active"] = False
    # Stream a single file into the container; no shared mount or API key.
    command = [
        "docker", "compose", "exec", "-T", "n8n", "sh", "-c",
        'set -eu; f=$(mktemp /tmp/n8n-import.XXXXXX); '
        'trap \'rm -f "$f"\' EXIT; cat > "$f"; '
        'n8n import:workflow --input="$f"',
    ]
    try:
        require_ready()
    except RuntimeProbeError as exc:
        parser.exit(1, f'BLOCKED import: {exc}\n')
    subprocess.run(command, input=json.dumps(workflow), text=True, check=True)
    print("Import command finished. Verify new workflow ID with make workflows.")


if __name__ == "__main__":
    main()
