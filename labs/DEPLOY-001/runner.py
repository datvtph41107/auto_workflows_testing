#!/usr/bin/env python3
"""DEPLOY-001: approved SHA only, single WSL operator, isolated loopback lab."""
import argparse
import fcntl
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile
import time
import urllib.request
import uuid
from deployment_result import export_result

ROOT = Path(__file__).resolve().parents[2]
STATE = ROOT / 'exports-private' / 'deploy-001'
SOURCE = 'labs/DEPLOY-001/backend/'
FILES = ('go.mod', 'main.go', 'main_test.go')
REPO = 'datvtph41107/auto_workflows_testing'
ORIGINS = {f'https://github.com/{REPO}', f'https://github.com/{REPO}.git', f'git@github.com:{REPO}.git', f'ssh://git@github.com/{REPO}.git'}
ACTIVE = 'deploy001-backend'
CANDIDATE = 'deploy001-candidate'
PREVIOUS = 'deploy001-previous'
NETWORK = 'auto-workflows-testing_default'
LABEL = 'workspace.lab=DEPLOY-001'
SHA = re.compile(r'[0-9a-f]{40}\Z')


def run(*args, cwd=ROOT, env=None, timeout=120):
    return subprocess.run(args, cwd=cwd, env=env, check=True, capture_output=True, text=True, timeout=timeout).stdout.strip()


def atomic(name, data):
    STATE.mkdir(parents=True, exist_ok=True, mode=0o700)
    with tempfile.NamedTemporaryFile(mode='w', dir=STATE, delete=False) as f:
        json.dump(data, f, indent=2)
        f.write('\n'); f.flush(); os.fsync(f.fileno())
        tmp = f.name
    os.replace(tmp, STATE / name)


def load(name):
    try:
        return json.loads((STATE / name).read_text())
    except FileNotFoundError:
        return {}


def check_origin():
    if run('git', 'remote', 'get-url', 'origin') not in ORIGINS:
        raise RuntimeError('unexpected origin; stop')


def remote_head():
    check_origin()
    # Dedicated local ref avoids races with ordinary developer FETCH_HEAD.
    run('git', 'fetch', '--no-tags', 'origin', 'refs/heads/dev:refs/deploy001/remote-dev', timeout=120)
    head = run('git', 'rev-parse', 'refs/deploy001/remote-dev')
    if not SHA.fullmatch(head):
        raise RuntimeError('invalid remote SHA')
    return head


def approval_head():
    check_origin()
    fields = run('git','ls-remote','--exit-code','origin','refs/heads/dev').split()
    if len(fields) != 2 or fields[1] != 'refs/heads/dev' or not SHA.fullmatch(fields[0]):
        raise RuntimeError('invalid approval revision')
    return fields[0]


def eligible(head, approval, state):
    if state.get('status') == 'running':
        raise RuntimeError('interrupted deployment: inspect containers and result before recovery')
    return approval.get('revision') == head and SHA.fullmatch(head) is not None and state.get('revision') != head


def inspect(name):
    # Listing then inspecting avoids interpreting arbitrary Docker errors as absence.
    names = run('docker', 'ps', '-a', '--format', '{{.Names}}').splitlines()
    if name not in names:
        return None
    c = json.loads(run('docker', 'inspect', name))[0]
    if c['Config'].get('Labels', {}).get('workspace.lab') != 'DEPLOY-001':
        raise RuntimeError(f'container {name} not owned by this lab')
    return c


def remove(name):
    if inspect(name) is not None:
        run('docker', 'rm', '-f', name)


def health(port, revision, attempts=30):
    for _ in range(attempts):
        try:
            with urllib.request.build_opener(urllib.request.ProxyHandler({})).open(f'http://127.0.0.1:{port}/health', timeout=2) as response:
                obj = json.loads(response.read(4096))
                if response.status == 200 and obj == {'status':'ok','service':ACTIVE,'revision':revision}:
                    return obj
        except (OSError, ValueError):
            pass
        time.sleep(1)
    raise RuntimeError(f'health verification failed: port {port}, expected {revision}')


def image(revision):
    # Only these approved files enter the build; no arbitrary command/Dockerfile from an issue.
    with tempfile.TemporaryDirectory(prefix='deploy001-') as td:
        path = Path(td)
        for name in FILES:
            blob = subprocess.check_output(['git','show',f'{revision}:{SOURCE}{name}'], cwd=ROOT, timeout=30)
            (path / name).write_bytes(blob)
        env = dict(os.environ, CGO_ENABLED='0', GOTOOLCHAIN='local', GOPROXY='off', GOSUMDB='off', GOWORK='off', GOFLAGS='', GOENV='off')
        run('go', 'test', './...', cwd=path, env=env, timeout=180)
        run('go', 'build', '-trimpath', '-ldflags', f'-X main.revision={revision}', '-o', 'app', '.', cwd=path, env=env, timeout=180)
        context = path / 'image'; context.mkdir()
        (path / 'app').rename(context / 'app')
        (context / 'Dockerfile').write_text('FROM scratch\nCOPY app /app\nUSER 65532:65532\nEXPOSE 8080\nENTRYPOINT ["/app"]\n')
        tag = f'deploy001-backend:{revision}'
        run('docker', 'build', '--network=none', '-t', tag, str(context), timeout=180)
        return run('docker', 'image', 'inspect', '--format', '{{.Id}}', tag)


def launch(name, port, image_id, revision, network=None):
    args = ['docker','run','-d','--name',name,'--label',LABEL,'--label',f'workspace.revision={revision}', '--read-only','--cap-drop=ALL','--security-opt=no-new-privileges','--memory=128m','--pids-limit=64','-p',f'127.0.0.1:{port}:8080']
    if network:
        args += ['--network',network,'--restart','unless-stopped']
    return run(*args, image_id)


def deploy(revision, progress=None):
    if progress is None:
        progress = {}
    progress['phase'] = 'preflight'
    if inspect(PREVIOUS) is not None or inspect(CANDIDATE) is not None:
        raise RuntimeError('leftover deployment containers: inspect manually; no automatic cleanup')
    old = inspect(ACTIVE)
    old_revision = old['Config']['Labels'].get('workspace.revision') if old else None
    if old and (not old_revision or not SHA.fullmatch(old_revision) or not old['State']['Running']):
        raise RuntimeError('existing runtime not in expected state')
    if old:
        health(18080, old_revision)
    run('docker','network','inspect',NETWORK)
    progress['phase'] = 'build'
    image_id = image(revision)
    progress['phase'] = 'candidate'
    try:
        launch(CANDIDATE,18081,image_id,revision)
        health(18081,revision)
    finally:
        remove(CANDIDATE)
    # Single-port cutover: brief interruption, no claim of zero downtime.
    progress['phase'] = 'cutover'
    try:
        if old:
            run('docker','stop',ACTIVE)
            run('docker','rename',ACTIVE,PREVIOUS)
        launch(ACTIVE,18080,image_id,revision,NETWORK)
        health(18080,revision)
    except Exception:
        if old:
            progress['rollback'] = 'unverified'
        if inspect(PREVIOUS) is not None:
            remove(ACTIVE)
            run('docker','rename',PREVIOUS,ACTIVE)
            run('docker','start',ACTIVE)
            health(18080,old_revision)
            progress.update(rollback='verified', rollback_revision=old_revision)
        elif old:
            # Stop or rename failed: preserve original container, restart if needed.
            existing=inspect(ACTIVE)
            if existing is None or existing['Id'] != old['Id']:
                raise RuntimeError('unexpected cutover state; manual recovery required')
            if not existing['State']['Running']:
                run('docker','start',ACTIVE)
            health(18080,old_revision)
            progress.update(rollback='verified', rollback_revision=old_revision)
        else:
            remove(ACTIVE)
        raise
    progress['phase'] = 'cleanup'
    if old:
        remove(PREVIOUS)
    return {'image_id':image_id,'health_url':'http://127.0.0.1:18080/health'}


def tick():
    state = load('result.json')
    if state.get('status') in ('succeeded', 'failed'):
        export_result(STATE, state)
    head = remote_head()
    if not eligible(head,load('approval.json'),state):
        print(f'NO_ACTION remote={head}', flush=True); return
    attempt_id = uuid.uuid4().hex
    progress = {}
    atomic('result.json', {'revision':head,'status':'running','attempt_id':attempt_id})
    try:
        result=deploy(head, progress)
    except Exception as exc:
        failed = {'revision':head,'status':'failed','attempt_id':attempt_id,'error':type(exc).__name__, **progress}
        atomic('result.json',failed)
        export_result(STATE, failed)
        # Local stderr only, do not publish raw logs.
        if isinstance(exc, subprocess.CalledProcessError):
            print((exc.stderr or '')[-2000:], flush=True)
        raise
    result.update(revision=head,status='succeeded',attempt_id=attempt_id,phase='complete')
    atomic('result.json',result)
    export_result(STATE, result)
    print(json.dumps(result),flush=True)


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    sub=parser.add_subparsers(dest='action',required=True)
    a=sub.add_parser('approve'); a.add_argument('revision')
    sub.add_parser('status'); sub.add_parser('once'); sub.add_parser('watch'); sub.add_parser('export-result')
    args=parser.parse_args()
    STATE.mkdir(parents=True,exist_ok=True,mode=0o700)
    if args.action=='status':
        print(json.dumps({'approval':load('approval.json'),'result':load('result.json')},indent=2)); return
    if args.action=='approve':
        if not SHA.fullmatch(args.revision) or args.revision != approval_head():
            parser.error('approval must match current origin/dev full SHA')
        atomic('approval.json',{'revision':args.revision}); print('Approved exact revision only.'); return
    with (STATE/'runner.lock').open('a') as lock:
        fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
        if args.action == 'export-result':
            print(json.dumps(export_result(STATE, load('result.json')), indent=2)); return
        while True:
            tick()
            if args.action=='once': return
            time.sleep(30)

if __name__=='__main__':
    main()
