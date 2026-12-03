#!/usr/bin/env python3
"""Read-only local readiness checks; no credential or connector claims."""
import shutil
import subprocess
import sys
from runtime import check_health, require_ready, RuntimeProbeError


def check(label, args):
    try:
        result = subprocess.run(args, text=True, stdout=subprocess.PIPE,
                                stderr=subprocess.PIPE, timeout=20)
        if result.returncode:
            print(f"BLOCKED {label} (exit {result.returncode})")
            return False
        print(f"PASS {label}: {result.stdout.strip() or 'ok'}")
        return True
    except (OSError, subprocess.TimeoutExpired) as exc:
        print(f"BLOCKED {label}: {type(exc).__name__}")
        return False


def probe(label, operation):
    try:
        operation()
    except RuntimeProbeError as exc:
        print(f'BLOCKED {label}: {exc}')
        return False
    print(f'PASS {label}: HTTP 200')
    return True


def main():
    checks = []
    for tool in ("git", "docker", "make", "curl", "python3"):
        found = shutil.which(tool) is not None
        print(f"{'PASS' if found else 'BLOCKED'} tool: {tool}")
        checks.append(found)
    checks.append(check("Git branch/status", ["git", "status", "--short", "--branch"]))
    checks.append(check("Local revision", ["git", "rev-parse", "HEAD"]))
    compose_ok = check("Compose configuration", ["docker", "compose", "config", "--quiet"])
    checks.append(compose_ok)
    checks.append(probe('n8n health', check_health))
    ready = probe('n8n database readiness', require_ready)
    checks.append(ready)
    if ready and compose_ok:
        checks.append(check("Workflow inventory (inspect names)", ["docker", "compose", "exec", "-T", "n8n", "n8n", "list:workflow"]))
    else:
        print('SKIPPED Workflow inventory: runtime or Compose not ready')
    print("REVIEW_REQUIRED: GitHub/Figma identity, credential scopes, archived workflows, session and service tests; not checked here.")
    return 0 if all(checks) else 1


if __name__ == "__main__":
    sys.exit(main())
