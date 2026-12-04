import json
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch
import runner as r
from deployment_result import event_from_result, export_result

SHA = 'a' * 40
OLD = 'b' * 40
ATTEMPT = 'c' * 32


class DeploymentResultTests(unittest.TestCase):
    def test_legacy_and_sanitization(self):
        result = {'revision': SHA, 'status': 'succeeded', 'image_id': 'private-image', 'error': 'secret'}
        event = event_from_result(result)
        self.assertEqual(event, event_from_result(result))
        self.assertTrue(event['legacy'])
        self.assertEqual(event['phase'], 'unknown')
        self.assertNotIn('image_id', event)
        self.assertNotIn('error', event)

    def test_verified_rollback(self):
        event = event_from_result({'revision': SHA, 'status': 'failed', 'attempt_id': ATTEMPT,
                                   'phase': 'cutover', 'rollback': 'verified', 'rollback_revision': OLD})
        self.assertEqual(event['event_id'], ATTEMPT)
        self.assertEqual(event['rollback_revision'], OLD)
        self.assertFalse(event['legacy'])

    def test_invalid_records(self):
        for result in ({}, {'revision': SHA, 'status': 'running'},
                       {'revision': SHA, 'status': 'failed', 'attempt_id': 'bad'},
                       {'revision': SHA, 'status': 'failed', 'rollback': 'verified'},
                       {'revision': SHA, 'status': 'succeeded', 'phase': 'build'}):
            with self.subTest(result=result), self.assertRaises(ValueError):
                event_from_result(result)

    def test_atomic_export(self):
        with tempfile.TemporaryDirectory() as tmp:
            state = Path(tmp)
            result = {'revision': SHA, 'status': 'succeeded', 'attempt_id': ATTEMPT, 'phase': 'complete'}
            first = export_result(state, result)
            file = state / 'notifications' / 'latest.json'
            self.assertEqual(json.loads(file.read_text()), first)
            self.assertEqual(file.stat().st_mode & 0o777, 0o644)
            mtime = file.stat().st_mtime_ns
            export_result(state, result)
            self.assertEqual(file.stat().st_mtime_ns, mtime)
            result.update(status='failed', phase='build', attempt_id='d' * 32)
            self.assertNotEqual(export_result(state, result)['event_id'], first['event_id'])
            self.assertEqual(list(file.parent.iterdir()), [file])

    def test_tick_exports_success_and_failure(self):
        for failed in (False, True):
            with self.subTest(failed=failed), tempfile.TemporaryDirectory() as tmp:
                state = Path(tmp)
                def deploy(revision, progress):
                    if failed:
                        progress.update(phase='cutover', rollback='verified', rollback_revision=OLD)
                        raise RuntimeError('synthetic failure')
                    return {'image_id': 'sha256:test'}
                with patch.object(r, 'STATE', state), patch.object(r, 'remote_head', return_value=SHA), patch.object(r, 'deploy', side_effect=deploy):
                    r.atomic('approval.json', {'revision': SHA})
                    if failed:
                        with self.assertRaisesRegex(RuntimeError, 'synthetic failure'):
                            r.tick()
                    else:
                        r.tick()
                    result = r.load('result.json')
                    event = json.loads((state / 'notifications' / 'latest.json').read_text())
                    self.assertEqual(event['event_id'], result['attempt_id'])
                    self.assertEqual(event['status'], 'failed' if failed else 'succeeded')
                    self.assertEqual(event['rollback'], 'verified' if failed else 'not_reported')
                    self.assertEqual(event_from_result(result), event)


if __name__ == '__main__':
    unittest.main()
