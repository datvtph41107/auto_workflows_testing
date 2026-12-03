#!/usr/bin/env python3
"""Build context from pinned local HEAD; only explicit manifest sources."""
import json
import subprocess

def git(*args):
    return subprocess.check_output(["git", *args], timeout=15).decode("utf-8")

def main():
    sha = git("rev-parse", "HEAD").strip()
    raw = git("show", f"{sha}:setup-manifest.json")
    m = json.loads(raw)
    docs = [(p, git("show", f"{sha}:{p}")) for p in m["mandatory_sources"]]
    print(f"# Portable context\nRevision: {sha}\nOFFLINE_READ_ONLY; verify live before any mutation.")
    print("\n## Source: setup-manifest.json\n\n" + raw)
    for path, content in docs:
        print(f"\n---\n\n## Source: {path}\n\n{content}")
if __name__ == "__main__":
    main()
