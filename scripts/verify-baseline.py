#!/usr/bin/env python3
"""Static baseline check. No Docker, credentials, or network."""
import json
from pathlib import Path
import re
import sys
from urllib.parse import urlsplit
from runtime import _runtime_url, RuntimeProbeError
ROOT = Path(__file__).resolve().parents[1]
def verify():
    m = json.loads((ROOT / "setup-manifest.json").read_text())
    assert m["protocol_version"] == "1.1"
    assert m["dispatch_enabled"] is False
    assert [s["id"] for s in m["steps"]] == [f"S{i:02}" for i in range(8)]
    url = urlsplit(_runtime_url())
    # Validate the fixed, single quoted loopback port mapping used by this lab.
    ports = re.findall(r'^\s*-\s*"127\.0\.0\.1:(\d+):5678"\s*$', (ROOT / 'compose.yaml').read_text(), re.MULTILINE)
    assert ports == [str(url.port)], 'runtime URL / Compose port mismatch'
    for step_id in ('S03', 'S07'):
        step = next(s for s in m['steps'] if s['id'] == step_id)
        assert 'database readiness' in step['acceptance'].lower(), step_id
    assert (ROOT / 'scripts/runtime.py').is_file()
    for p in m["mandatory_sources"]:
        assert (ROOT / p).is_file(), p
    template = (ROOT / "docs/onboarding/RESPONSE-TEMPLATE.md").read_text()
    for step in m["steps"]:
        assert f'| {step["id"]} |' in template, step["id"]
    expected = set()
    for entry in m["required_workflows"]:
        p = ROOT / entry["path"]
        expected.add(p.name)
        w = json.loads(p.read_text())
        assert w["name"] == entry["name"] and w["active"] is False
        nodes = w["nodes"]
        names = [n["name"] for n in nodes]
        assert len(names) == len(set(names))
        assert len({n["id"] for n in nodes}) == len(nodes)
        assert names[0] == "Manual Trigger"
        assert all("credentials" not in n for n in nodes)
        assert not any("schedule" in n["type"].lower() or "webhook" in n["type"].lower() for n in nodes)
        for a,b in zip(names,names[1:]):
            assert w["connections"][a]["main"][0] == [{"node":b,"type":"main","index":0}]
        methods = [n["parameters"]["method"] for n in nodes if n["type"] == "n8n-nodes-base.httpRequest"]
        assert methods == (["GET","GET"] if p.name == "setup-read.json" else ["GET","PATCH"])
    assert {p.name for p in (ROOT/"workflows").glob("*.json")} == expected
    print("PASS baseline 1.1: manifest, mandatory files, S00-S07, readiness contract, two manual workflows, no embedded credentials")
if __name__ == "__main__":
    try:
        verify()
    except (AssertionError, OSError, KeyError, ValueError, RuntimeProbeError) as exc:
        print(f"BLOCKED baseline: {exc}", file=sys.stderr)
        sys.exit(1)
