import unittest
from unittest.mock import patch, Mock, call
import runner as r

SHA='a'*40
OLD='b'*40
OLD_C={'Id':'old','Config':{'Labels':{'workspace.revision':OLD}},'State':{'Running':True}}

class RunnerTests(unittest.TestCase):
    def test_approval_required(self):
        self.assertFalse(r.eligible(SHA,{},{}))
        self.assertFalse(r.eligible(SHA,{'revision':OLD},{}))
        self.assertTrue(r.eligible(SHA,{'revision':SHA},{}))
        self.assertFalse(r.eligible(SHA,{'revision':SHA},{'revision':SHA,'status':'succeeded'}))
        self.assertFalse(r.eligible(SHA,{'revision':SHA},{'revision':SHA,'status':'failed'}))
    def test_interrupted(self):
        with self.assertRaisesRegex(RuntimeError,'interrupted'):
            r.eligible(SHA,{'revision':SHA},{'revision':OLD,'status':'running'})
    @patch.object(r,'run')
    def test_wrong_origin(self,run):
        run.return_value='https://example.com/repo.git'
        with self.assertRaisesRegex(RuntimeError,'origin'):
            r.remote_head()
        self.assertEqual(run.call_count,1)
    @patch.object(r,'run')
    def test_unowned_container(self,run):
        run.side_effect=['deploy001-backend','[{"Config":{"Labels":{}}}]']
        with self.assertRaisesRegex(RuntimeError,'not owned'):
            r.inspect(r.ACTIVE)
    @patch.object(r,'image')
    @patch.object(r,'run')
    @patch.object(r,'inspect')
    def test_leftover_blocks(self,inspect,run,image):
        inspect.return_value=OLD_C
        with self.assertRaisesRegex(RuntimeError,'leftover'):
            r.deploy(SHA)
        run.assert_not_called(); image.assert_not_called()
    @patch.object(r,'remove')
    @patch.object(r,'launch')
    @patch.object(r,'health')
    @patch.object(r,'image')
    @patch.object(r,'run')
    @patch.object(r,'inspect')
    def test_candidate_fail_preserves_active(self,inspect,run,image,health,launch,remove):
        inspect.side_effect=[None,None,OLD_C]
        image.return_value='sha256:example'
        health.side_effect=[{},RuntimeError('candidate failed')]
        with self.assertRaisesRegex(RuntimeError,'candidate failed'):
            r.deploy(SHA)
        self.assertEqual(run.call_args_list,[call('docker','network','inspect',r.NETWORK)])
        self.assertEqual(launch.call_args_list,[call(r.CANDIDATE,18081,'sha256:example',SHA)])
        remove.assert_called_once_with(r.CANDIDATE)
    @patch.object(r,'remove')
    @patch.object(r,'launch')
    @patch.object(r,'health')
    @patch.object(r,'image')
    @patch.object(r,'run')
    @patch.object(r,'inspect')
    def test_failed_cutover_rolls_back(self,inspect,run,image,health,launch,remove):
        inspect.side_effect=[None,None,OLD_C,OLD_C]
        image.return_value='sha256:example'
        health.side_effect=[{},{},RuntimeError('new failed'),{}]
        with self.assertRaisesRegex(RuntimeError,'new failed'):
            r.deploy(SHA)
        self.assertEqual(run.call_args_list,[call('docker','network','inspect',r.NETWORK),call('docker','stop',r.ACTIVE),call('docker','rename',r.ACTIVE,r.PREVIOUS),call('docker','rename',r.PREVIOUS,r.ACTIVE),call('docker','start',r.ACTIVE)])
        self.assertEqual(health.call_args_list[-1],call(18080,OLD))
        self.assertEqual(remove.call_args_list,[call(r.CANDIDATE),call(r.ACTIVE)])
    @patch.object(r,'remove')
    @patch.object(r,'launch')
    @patch.object(r,'health')
    @patch.object(r,'image')
    @patch.object(r,'run')
    @patch.object(r,'inspect')
    def test_success(self,inspect,run,image,health,launch,remove):
        inspect.side_effect=[None,None,None]
        image.return_value='sha256:example'
        result=r.deploy(SHA)
        self.assertEqual(result['image_id'],'sha256:example')
        self.assertEqual(launch.call_args_list[-1],call(r.ACTIVE,18080,'sha256:example',SHA,r.NETWORK))
        self.assertEqual(health.call_args_list,[call(18081,SHA),call(18080,SHA)])
    @patch.object(r,'deploy')
    @patch.object(r,'load')
    @patch.object(r,'remote_head',return_value=SHA)
    @patch.object(r,'atomic')
    def test_no_approval_no_deployment(self,atomic,head,load,deploy):
        load.return_value={}
        r.tick()
        deploy.assert_not_called(); atomic.assert_not_called()

if __name__=='__main__': unittest.main()
