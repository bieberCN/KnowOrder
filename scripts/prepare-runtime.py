"""Create private runtime settings without displaying or rotating existing secrets."""
from pathlib import Path
import argparse
import json
import os
import secrets

ROOT = Path(__file__).resolve().parents[1]
REQUIRED_SECRETS = ('DB_PASSWORD', 'REDIS_PASSWORD', 'JWT_SECRET', 'SYSTEM_AES_KEY', 'SYSTEM_SIGNING_KEY')


def parse_env(path):
    result = {}
    for number, line in enumerate(path.read_text().splitlines(), 1):
        line = line.strip()
        if not line or line.startswith('#'):
            continue
        if '=' not in line:
            raise ValueError(f'Invalid env entry at line {number}; values not displayed.')
        key, value = line.split('=', 1)
        if not key.replace('_', '').isalnum() or key in result:
            raise ValueError(f'Invalid or duplicate env key at line {number}.')
        result[key] = value
    return result


def validate(values):
    for key in REQUIRED_SECRETS:
        if not values.get(key):
            raise ValueError(f'Missing required setting: {key}; existing file retained.')
    if len(values['SYSTEM_AES_KEY'].encode()) != 32:
        raise ValueError('SYSTEM_AES_KEY must contain exactly 32 bytes; it was not replaced.')
    if len(values['JWT_SECRET']) < 32:
        raise ValueError('JWT_SECRET must contain at least 32 characters.')
    if values.get('WEKNORA_VERSION') != 'v0.9.1':
        raise ValueError('Image version differs from the verified bootstrap baseline; review before running.')
    port = values.get('FRONTEND_PORT', '')
    if not port.isdigit() or not 1024 <= int(port) <= 65535:
        raise ValueError('FRONTEND_PORT must be an integer between 1024 and 65535.')


def prepare(root=ROOT):
    root = Path(root).resolve()
    runtime = root / '.runtime'
    if runtime.is_symlink():
        raise ValueError('Runtime directory cannot be a symbolic link.')
    runtime.mkdir(mode=0o700, exist_ok=True)
    os.chmod(runtime, 0o700)
    env = runtime / '.env'
    if env.is_symlink():
        raise ValueError('Runtime env cannot be a symbolic link.')
    source_env = root / 'weknora/.env'
    if source_env.exists() or source_env.is_symlink():
        if source_env.is_symlink():
            if source_env.resolve() != env:
                raise ValueError('Upstream env points elsewhere; review existing configuration before using the launcher.')
        elif source_env.is_file():
            raise ValueError('An upstream .env already exists; migrate it explicitly to .runtime/.env before launching. Existing keys were not changed.')
        else:
            raise ValueError('Unexpected upstream env path.')
    created = not env.exists()
    if created:
        values = {
            'WEKNORA_VERSION': 'v0.9.1', 'GIN_MODE': 'release', 'TZ': 'Asia/Shanghai',
            'LOG_LEVEL': 'info', 'LLM_DEBUG_LOG': 'false', 'AUTO_MIGRATE': 'true',
            'APP_HOST': 'app', 'APP_PORT': '8080', 'FRONTEND_PORT': '18080',
            'DOCREADER_ADDR': 'docreader:50051', 'DOCREADER_TRANSPORT': 'grpc',
            'DB_DRIVER': 'postgres', 'DB_HOST': 'postgres', 'DB_PORT': '5432',
            'DB_USER': 'knoworder', 'DB_NAME': 'KnowOrder', 'DB_PASSWORD': secrets.token_hex(24),
            'STREAM_MANAGER_TYPE': 'redis', 'REDIS_ADDR': 'redis:6379', 'REDIS_DB': '0',
            'REDIS_PASSWORD': secrets.token_hex(24), 'REDIS_PREFIX': 'knoworder:',
            'STORAGE_TYPE': 'local', 'LOCAL_STORAGE_BASE_DIR': '/data/files',
            'RETRIEVE_DRIVER': 'postgres', 'OLLAMA_OPTIONAL': 'true',
            'OLLAMA_BASE_URL': 'http://host.docker.internal:11434',
            'JWT_SECRET': secrets.token_hex(32), 'SYSTEM_AES_KEY': secrets.token_hex(16),
            'SYSTEM_SIGNING_KEY': secrets.token_hex(32),
            'WEKNORA_SANDBOX_DOCKER_ENABLED': 'false', 'LANGFUSE_ENABLED': 'false',
            'LANGFUSE_PUBLIC_KEY': '', 'LANGFUSE_SECRET_KEY': '',
            'DISABLE_REGISTRATION': 'false', 'WEKNORA_TENANT_ENABLE_CROSS_TENANT_ACCESS': 'false',
            'CONCURRENCY_POOL_SIZE': '1', 'DOCREADER_GRPC_MAX_WORKERS': '1',
            'DOCREADER_PREPROCESS_MAX_WORKERS': '1', 'DOCREADER_PREPROCESS_THREADS': '1',
        }
        validate(values)
        content = '# KnowOrder private runtime configuration. Keep keys stable and include this file in private backups.\n'
        content += ''.join(f'{k}={v}\n' for k, v in values.items())
        fd = os.open(env, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
        with os.fdopen(fd, 'w') as out:
            out.write(content)
    values = parse_env(env)
    validate(values)
    os.chmod(env, 0o600)
    if (root / 'weknora/docker-compose.yml').is_file() and not source_env.is_symlink():
        source_env.symlink_to(env)
    return {'env_path': str(env), 'created': created, 'values_displayed': False,
            'frontend_url': f'http://127.0.0.1:{values["FRONTEND_PORT"]}',
            'source_present': (root / 'weknora/docker-compose.yml').is_file(),
            'services_started': False}


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root', type=Path, default=ROOT)
    args = parser.parse_args()
    try:
        print(json.dumps(prepare(args.root), ensure_ascii=False))
    except (OSError, ValueError) as error:
        raise SystemExit(str(error))
