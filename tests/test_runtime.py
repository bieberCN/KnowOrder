import importlib.util
import json
import os
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest

ROOT=Path(__file__).resolve().parents[1]
spec=importlib.util.spec_from_file_location('prepare_runtime',ROOT/'scripts/prepare-runtime.py')
runtime=importlib.util.module_from_spec(spec)
spec.loader.exec_module(runtime)


class RuntimeTests(unittest.TestCase):
    def test_config_has_distinct_secrets_and_private_permissions(self):
        with TemporaryDirectory() as tmp:
            report=runtime.prepare(Path(tmp))
            env=Path(report['env_path'])
            values=runtime.parse_env(env)
            self.assertTrue(report['created'])
            self.assertEqual(os.stat(env).st_mode & 0o777,0o600)
            self.assertEqual(os.stat(env.parent).st_mode & 0o777,0o700)
            self.assertEqual(len(values['SYSTEM_AES_KEY'].encode()),32)
            self.assertEqual(len(set(values[k] for k in runtime.REQUIRED_SECRETS)),5)
            self.assertEqual(values['WEKNORA_VERSION'],'v0.9.1')
            self.assertNotIn(values['DB_PASSWORD'],json.dumps(report))

    def test_rerun_keeps_existing_keys(self):
        with TemporaryDirectory() as tmp:
            first=runtime.prepare(Path(tmp))
            env=Path(first['env_path'])
            before=env.read_bytes()
            second=runtime.prepare(Path(tmp))
            self.assertFalse(second['created'])
            self.assertTrue(before==env.read_bytes(),'Existing runtime keys were changed')

    def test_upstream_uses_same_env_via_symlink(self):
        with TemporaryDirectory() as tmp:
            root=Path(tmp)
            source=root/'weknora'
            source.mkdir()
            (source/'docker-compose.yml').write_text('services: {}\n')
            report=runtime.prepare(root)
            self.assertEqual((source/'.env').resolve(),Path(report['env_path']))
            self.assertTrue(report['source_present'])
            self.assertFalse(runtime.prepare(root)['created'])

    def test_existing_upstream_configuration_not_overwritten(self):
        with TemporaryDirectory() as tmp:
            root=Path(tmp)
            (root/'weknora').mkdir()
            env=root/'weknora/.env'
            env.write_text('EXISTING_CONFIGURATION=true\n')
            with self.assertRaisesRegex(ValueError,'already exists'):
                runtime.prepare(root)
            self.assertEqual(env.read_text(),'EXISTING_CONFIGURATION=true\n')

    def test_runtime_symlink_is_refused(self):
        with TemporaryDirectory() as tmp:
            root=Path(tmp)
            (root/'other').mkdir()
            (root/'.runtime').symlink_to(root/'other',target_is_directory=True)
            with self.assertRaises(ValueError):
                runtime.prepare(root)
            self.assertEqual(list((root/'other').iterdir()),[])

    def test_invalid_existing_aes_key_not_rotated(self):
        with TemporaryDirectory() as tmp:
            root=Path(tmp)
            path=Path(runtime.prepare(root)['env_path'])
            values=runtime.parse_env(path)
            values['SYSTEM_AES_KEY']='invalid'
            path.write_text(''.join(f'{k}={v}\n' for k,v in values.items()))
            before=path.read_bytes()
            with self.assertRaisesRegex(ValueError,'exactly 32 bytes'):
                runtime.prepare(root)
            self.assertTrue(before==path.read_bytes(),'Invalid configuration was silently replaced')

    def test_invalid_port_fails_without_modifying_existing_keys(self):
        with TemporaryDirectory() as tmp:
            root=Path(tmp)
            path=Path(runtime.prepare(root)['env_path'])
            values=runtime.parse_env(path)
            values['FRONTEND_PORT']='not-a-port'
            path.write_text(''.join(f'{k}={v}\n' for k,v in values.items()))
            with self.assertRaisesRegex(ValueError,'FRONTEND_PORT'):
                runtime.prepare(root)


if __name__=='__main__':
    unittest.main()
