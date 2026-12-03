#!/usr/bin/env python3
"""Emit a portable baseline snapshot from one local Git revision, no secrets scanned."""
import subprocess
import sys

PATHS = (
    "README.md", "AGENTS.md", ".agent/BOOTSTRAP.md", ".agent/PROJECT.md",
    ".agent/COMMANDS.md", "TODO.md", ".agent/HANDOFF.md",
    "docs/requirements/REQ-004.md", "docs/operations/SESSION-PROTOCOL.md",
    "docs/operations/ACCESS.md", "docs/onboarding/RESET-001.md",
    "docs/onboarding/SETUP.md",
)

def git(*args):
    return subprocess.check_output(["git", *args], timeout=10).decode("utf-8")

def main():
    revision = git("rev-parse", "HEAD").strip()
    docs = [(path, git("show", f"{revision}:{path}")) for path in PATHS]
    print(f"# Portable project context\nRevision: {revision}\nLocal snapshot; verify live revision before writes. No raw chat or credentials intended; review before sharing.")
    for path, content in docs:
        print(f"\n---\n\n## Source: {path}\n\n{content}")
    return 0

if __name__ == "__main__":
    sys.exit(main())
