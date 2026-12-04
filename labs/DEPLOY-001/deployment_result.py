"""Expose only a bounded, sanitized deployment receipt to n8n."""
import hashlib
import json
import os
import re
import tempfile

SHA = re.compile(r'[0-9a-f]{40}\Z')
ATTEMPT = re.compile(r'[0-9a-f]{32}\Z')
PHASES = {'preflight', 'build', 'candidate', 'cutover', 'cleanup', 'complete', 'unknown'}


def event_from_result(result):
    revision = result.get('revision')
    status = result.get('status')
    if not isinstance(revision, str) or not SHA.fullmatch(revision) or status not in ('succeeded', 'failed'):
        raise ValueError('no valid terminal deployment result')
    attempt = result.get('attempt_id')
    legacy = attempt is None
    if legacy:
        attempt = hashlib.sha256(('legacy:' + revision + ':' + status).encode()).hexdigest()[:32]
    if not isinstance(attempt, str) or not ATTEMPT.fullmatch(attempt):
        raise ValueError('invalid deployment attempt')
    phase = result.get('phase', 'unknown')
    rollback = result.get('rollback', 'not_reported')
    restored = result.get('rollback_revision')
    if phase not in PHASES or rollback not in ('verified', 'unverified', 'not_reported'):
        raise ValueError('invalid deployment metadata')
    if status == 'succeeded' and (rollback != 'not_reported' or phase not in ('complete', 'unknown')):
        raise ValueError('inconsistent success metadata')
    if rollback == 'verified':
        if status != 'failed' or phase != 'cutover' or not isinstance(restored, str) or not SHA.fullmatch(restored):
            raise ValueError('invalid rollback metadata')
    elif restored is not None:
        raise ValueError('unexpected restored revision')
    event = {'schema': 1, 'service': 'deploy001-backend', 'event_id': attempt,
             'revision': revision, 'status': status, 'phase': phase,
             'rollback': rollback, 'legacy': legacy}
    if restored is not None:
        event['rollback_revision'] = restored
    return event


def export_result(state, result):
    event = event_from_result(result)
    directory = state / 'notifications'
    directory.mkdir(mode=0o755, parents=True, exist_ok=True)
    dest = directory / 'latest.json'
    payload = json.dumps(event, sort_keys=True, indent=2) + '\n'
    if dest.exists() and dest.read_text() == payload:
        return event
    tmp = None
    try:
        with tempfile.NamedTemporaryFile(mode='w', dir=directory, delete=False) as f:
            tmp = f.name
            f.write(payload)
            f.flush()
            os.fchmod(f.fileno(), 0o644)
            os.fsync(f.fileno())
        os.replace(tmp, dest)
        fd = os.open(directory, os.O_RDONLY | os.O_DIRECTORY)
        try:
            os.fsync(fd)
        finally:
            os.close(fd)
    finally:
        if tmp is not None and os.path.exists(tmp):
            os.unlink(tmp)
    return event
