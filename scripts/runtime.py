#!/usr/bin/env python3
"""Shared local n8n liveness and database readiness policy."""
import argparse
import json
from pathlib import Path
import subprocess
import sys
import time
from urllib.parse import urlsplit

ROOT = Path(__file__).resolve().parents[1]
REQUEST_TIMEOUT = 3.0
STARTUP_TIMEOUT = 120.0
RETRY_INTERVAL = 2.0
HEALTH = '/healthz'
READINESS = '/healthz/readiness'


class RuntimeProbeError(RuntimeError):
    def __init__(self, message, *, retryable=False):
        super().__init__(message)
        self.retryable = retryable


def _runtime_url():
    try:
        url = json.loads((ROOT / 'setup-manifest.json').read_text(encoding='utf-8'))['runtime']['url']
        parsed = urlsplit(url)
        if (parsed.scheme != 'http' or parsed.hostname not in ('localhost', '127.0.0.1')
                or parsed.username or parsed.password or parsed.path not in ('', '/')
                or parsed.query or parsed.fragment or not parsed.port):
            raise ValueError('expected local HTTP URL with explicit port')
        return url.rstrip('/')
    except (OSError, ValueError, KeyError, TypeError, AttributeError) as exc:
        raise RuntimeProbeError('Invalid runtime URL in setup-manifest.json') from exc


def _probe(path, timeout):
    url = _runtime_url() + path
    command = ['curl', '-q', '--silent', '--show-error', '--noproxy', '*',
               '--max-time', f'{timeout:.6f}', '--output', '/dev/null',
               '--write-out', '%{http_code}', url]
    try:
        result = subprocess.run(command, capture_output=True, text=True, timeout=timeout + 0.25)
    except subprocess.TimeoutExpired as exc:
        raise RuntimeProbeError(f'{path}: request timed out', retryable=True) from exc
    except OSError as exc:
        raise RuntimeProbeError(f'{path}: cannot start curl') from exc
    if result.returncode:
        raise RuntimeProbeError(f'{path}: curl exit {result.returncode}',
                                retryable=result.returncode in (6, 7, 18, 28, 52, 55, 56))
    status = result.stdout.strip()
    if status != '200':
        raise RuntimeProbeError(f'{path}: HTTP {status}', retryable=status in ('500', '502', '503', '504'))


def check_health():
    _probe(HEALTH, REQUEST_TIMEOUT)


def require_ready():
    _probe(READINESS, REQUEST_TIMEOUT)


def wait_ready():
    deadline = time.monotonic() + STARTUP_TIMEOUT
    last = 'no successful response'
    while (remaining := deadline - time.monotonic()) > 0.001:
        try:
            _probe(READINESS, min(REQUEST_TIMEOUT, remaining))
            if time.monotonic() <= deadline:
                return
            break
        except RuntimeProbeError as exc:
            if not exc.retryable:
                raise
            last = str(exc)
        time.sleep(max(0, min(RETRY_INTERVAL, deadline - time.monotonic())))
    raise RuntimeProbeError(f'Readiness deadline exceeded: {last}')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('action', choices=('health', 'readiness', 'wait-ready'))
    args = parser.parse_args()
    try:
        {'health': check_health, 'readiness': require_ready, 'wait-ready': wait_ready}[args.action]()
    except RuntimeProbeError as exc:
        print(f'BLOCKED {args.action}: {exc}', file=sys.stderr)
        return 1
    print(f'PASS {args.action}: HTTP 200')
    return 0


if __name__ == '__main__':
    sys.exit(main())
