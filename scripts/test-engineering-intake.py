#!/usr/bin/env python3
"""Test the published local Engineering Intake workflow with synthetic inputs."""
import json
from pathlib import Path
from urllib.request import Request, urlopen
from urllib.error import HTTPError, URLError

URL = "http://localhost:5679/webhook/engineering-intake"
FIXTURES = Path(__file__).resolve().parents[1] / "fixtures" / "engineering-intake"
CASES = {
    "valid": (200, {"request_id": "REQ-DEMO-001", "title": "Build account settings",
                    "description": "Allow users to change notification preferences",
                    "department": "engineering", "status": "pending", "source": "webhook"}),
    "valid-second": (200, {"request_id": "REQ-DEMO-002", "title": "Add health endpoint",
                           "description": "Return runtime health", "department": "engineering",
                           "status": "pending", "source": "webhook"}),
}
ERROR = {"error":"invalid_requirement","message":"request_id, title and description must be non-empty strings; department must be engineering"}
for name in ("missing-title", "empty-title", "invalid-type", "invalid-department",
             "invalid-description", "invalid-request-id"):
    CASES[name] = (400, ERROR)

def main():
    failed = 0
    for name, (expected_status, expected_body) in CASES.items():
        request = Request(URL, data=(FIXTURES / f"{name}.json").read_bytes(),
                          headers={"Content-Type": "application/json"}, method="POST")
        try:
            try:
                response = urlopen(request, timeout=10)
            except HTTPError as exc:
                response = exc
            with response:
                status = response.code
                raw = response.read().decode("utf-8")
            body = json.loads(raw)
            ok = status == expected_status and body == expected_body
            print(f"{'PASS' if ok else 'FAIL'} {name}: HTTP {status} {raw}")
            failed += not ok
        except (URLError, TimeoutError, ValueError) as exc:
            print(f"FAIL {name}: {exc}")
            failed += 1
    print(f"{len(CASES) - failed}/{len(CASES)} passed")
    return int(failed != 0)

if __name__ == "__main__":
    raise SystemExit(main())
