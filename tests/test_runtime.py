import contextlib
import io
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import threading
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from unittest.mock import patch

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / 'scripts'))
import runtime
import doctor


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        code = self.server.responses.pop(0) if self.server.responses else 503
        self.send_response(code)
        if code == 302:
            self.send_header('Location', '/healthz')
        self.end_headers()

    def log_message(self, *_):
        pass


class RuntimeTests(unittest.TestCase):
    def setUp(self):
        self.server = ThreadingHTTPServer(('127.0.0.1', 0), Handler)
        self.server.responses = []
        self.thread = threading.Thread(target=self.server.serve_forever, daemon=True)
        self.thread.start()
        self.addCleanup(self.server.server_close)
        self.addCleanup(self.server.shutdown)
        self.url = f'http://127.0.0.1:{self.server.server_port}'
        p = patch.object(runtime, '_runtime_url', return_value=self.url)
        p.start()
        self.addCleanup(p.stop)

    def test_health(self):
        self.server.responses = [200]
        runtime.check_health()

    def test_ready(self):
        self.server.responses = [200]
        runtime.require_ready()

    def test_non_200(self):
        for status in (204, 302, 401, 403, 404, 500, 503):
            with self.subTest(status=status):
                self.server.responses = [status]
                with self.assertRaises(runtime.RuntimeProbeError):
                    runtime.require_ready()

    def test_retry(self):
        self.server.responses = [503, 200]
        with patch.object(runtime, 'RETRY_INTERVAL', 0.01):
            runtime.wait_ready()

    def test_nonretryable(self):
        self.server.responses = [404, 200]
        with self.assertRaises(runtime.RuntimeProbeError):
            runtime.wait_ready()
        self.assertEqual(self.server.responses, [200])

    def test_deadline(self):
        with patch.object(runtime, 'STARTUP_TIMEOUT', 0.08), patch.object(runtime, 'RETRY_INTERVAL', 0.01):
            with self.assertRaisesRegex(runtime.RuntimeProbeError, 'deadline'):
                runtime.wait_ready()

    def test_timeout(self):
        with patch.object(runtime.subprocess, 'run', side_effect=subprocess.TimeoutExpired('curl', 3)):
            with self.assertRaises(runtime.RuntimeProbeError):
                runtime.require_ready()

    def test_curl_failure(self):
        with patch.object(runtime.subprocess, 'run', return_value=subprocess.CompletedProcess([], 7, '000', '')):
            with self.assertRaises(runtime.RuntimeProbeError):
                runtime.require_ready()

    def test_probe_command_isolation(self):
        with patch.object(runtime.subprocess, 'run', return_value=subprocess.CompletedProcess([], 0, '200', '')) as run:
            runtime.require_ready()
        cmd = run.call_args.args[0]
        self.assertEqual(cmd[:2], ['curl', '-q'])
        self.assertIn('--noproxy', cmd)
        self.assertNotIn('--location', cmd)

    def test_doctor_skips_inventory(self):
        with patch.object(doctor, 'check', return_value=True) as check, patch.object(doctor, 'check_health'), patch.object(doctor, 'require_ready', side_effect=runtime.RuntimeProbeError('not ready')), contextlib.redirect_stdout(io.StringIO()) as out:
            self.assertEqual(doctor.main(), 1)
        self.assertFalse(any('list:workflow' in str(call) for call in check.call_args_list))
        self.assertIn('SKIPPED Workflow inventory', out.getvalue())


class ConfigurationTests(unittest.TestCase):
    def test_runtime_url(self):
        with tempfile.TemporaryDirectory() as d, patch.object(runtime, 'ROOT', Path(d)):
            file = Path(d) / 'setup-manifest.json'
            for value in ({}, {'runtime': {'url': 'https://example.com:443'}}, {'runtime': {'url': 'http://localhost'}}, {'runtime': {'url': 'http://localhost:5679/path'}}):
                file.write_text(json.dumps(value))
                with self.assertRaises(runtime.RuntimeProbeError):
                    runtime._runtime_url()
            file.write_text(json.dumps({'runtime': {'url': 'http://localhost:5679'}}))
            self.assertEqual(runtime._runtime_url(), 'http://localhost:5679')

    def test_remaining_budget(self):
        with patch.object(runtime, 'STARTUP_TIMEOUT', .05), patch.object(runtime, '_probe') as probe:
            runtime.wait_ready()
            self.assertGreater(probe.call_args.args[1], 0)
            self.assertLessEqual(probe.call_args.args[1], .05)


class EntryPointTests(unittest.TestCase):
    def test_entry_points_block_without_docker(self):
        # Fake commands: readiness always returns 503; any docker invocation leaves a marker.
        with tempfile.TemporaryDirectory() as d:
            directory = Path(d)
            marker = directory / 'docker-called'
            for name, body in [('curl', 'printf 503'), ('docker', f'touch "{marker}"; exit 99')]:
                f = directory / name
                f.write_text('#!/bin/sh\n' + body + '\n')
                f.chmod(0o755)
            env = dict(os.environ, PATH=str(directory) + os.pathsep + os.environ['PATH'])
            definition = directory / 'workflow.json'
            definition.write_text(json.dumps({'name':'test','nodes':[{}],'connections':{},'active':False}))
            for cmd in [['make','workflows'], ['make','execute','ID=synthetic'], ['make','import-new',f'FILE={definition}'], [sys.executable,'scripts/import-workflow.py',str(definition)]]:
                with self.subTest(cmd=cmd):
                    p = subprocess.run(cmd, cwd=ROOT, env=env, capture_output=True, text=True, timeout=10)
                    self.assertNotEqual(p.returncode, 0)
                    self.assertIn('BLOCKED', p.stderr)
                    self.assertFalse(marker.exists())
            p = subprocess.run(['make','execute'], cwd=ROOT, env=env, capture_output=True, text=True)
            self.assertIn('Usage:', p.stdout)
            self.assertFalse(marker.exists())
            # Ready probe permits the fake command; its failure remains visible.
            (directory/'curl').write_text('#!/bin/sh\nprintf 200\n')
            p = subprocess.run(['make','workflows'], cwd=ROOT, env=env, capture_output=True, text=True)
            self.assertNotEqual(p.returncode, 0)
            self.assertTrue(marker.exists())


if __name__ == '__main__':
    unittest.main()
