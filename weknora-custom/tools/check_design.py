"""Validate the design examples. This does not run or test WeKnora."""
from copy import deepcopy
from pathlib import Path, PurePosixPath
from urllib.parse import urlparse
import json
import re
import sys

try:
    from jsonschema import Draft7Validator, FormatChecker, ValidationError
except ImportError:
    raise SystemExit('需要支持 Draft 7 的 jsonschema 才能检查设计契约；未执行任何产品集成测试。')

BASE = Path(__file__).resolve().parents[1]
schema = json.loads((BASE / 'contracts/knowledge-pack.schema.json').read_text())
example = json.loads((BASE / 'examples/knowledge-pack.json').read_text())
lock = json.loads((BASE / 'upstream.lock.json').read_text())
Draft7Validator.check_schema(schema)
validator = Draft7Validator(schema, format_checker=FormatChecker())


def safe_path(path, allow_root=True):
    if not isinstance(path, str) or (not allow_root and not path):
        raise ValueError('路径为空或类型不正确')
    if not path:
        return
    if path.startswith('/') or '\\' in path or ':' in path or any(ord(c) < 32 for c in path):
        raise ValueError('路径必须是安全的相对路径')
    parts = path.split('/')
    if any(p in ('', '.', '..') or p != p.strip() or p.endswith('.') for p in parts):
        raise ValueError('路径不规范或包含穿越片段')
    if len(parts) > 16 or len(path.encode('utf-8')) > 1024 or any(len(p.encode('utf-8')) > 128 for p in parts):
        raise ValueError('路径超过上游目录限制')


def validate_pack(pack):
    validator.validate(pack)
    folders = [item['path'] for item in pack['taxonomy']['folders']]
    if len(set(folders)) != len(folders):
        raise ValueError('分类路径重复')
    for folder in folders:
        safe_path(folder, allow_root=False)
        parent = str(PurePosixPath(folder).parent)
        if parent != '.' and parent not in folders:
            raise ValueError('层级分类缺少父目录')
    paths = set()
    tags = set(pack['taxonomy']['tags'])
    for doc in pack['documents']:
        safe_path(doc['relative_path'], allow_root=False)
        safe_path(doc['folder_path'])
        if doc['relative_path'] in paths:
            raise ValueError('文档路径重复')
        paths.add(doc['relative_path'])
        if doc['folder_path'] and doc['folder_path'] not in folders:
            raise ValueError('文档引用了未知分类')
        if set(doc['tags']) - tags:
            raise ValueError('文档引用了未知标签')
    if pack['processing']['classification_mode'] == 'auto_unlocked' and not pack['taxonomy']['respect_manual_locks']:
        raise ValueError('自动分类必须尊重人工锁定')
    source_ids = set()
    for source in pack.get('sources', []):
        if source['id'] in source_ids:
            raise ValueError('来源 ID 重复')
        source_ids.add(source['id'])
        u = urlparse(source['url'])
        if u.scheme != 'https' or not u.hostname or u.username or u.password or u.query or u.fragment:
            raise ValueError('清单只接受无凭证、无查询令牌的 HTTPS 来源；复杂 URL 在目标环境配置')
    # DNS/IP allow-lists, cron parsing, authorization and import/application approval
    # remain server responsibilities. This checker does not perform network calls.


count = 0


def check(name, fn):
    global count
    fn()
    count += 1
    print('PASS', name)


def rejected(pack):
    try:
        validate_pack(pack)
    except (ValidationError, ValueError):
        return
    raise AssertionError('无效示例未被拒绝')


def changed(change):
    pack = deepcopy(example)
    change(pack)
    return pack


check('知识库包 schema 与通用示例合法', lambda: validate_pack(example))
check('未知版本拒绝', lambda: rejected(changed(lambda p: p.update(schema_version='2.0'))))
check('包不能携带 API 密钥', lambda: rejected(changed(lambda p: p.update(api_key='example-not-a-secret'))))
check('嵌套模型配置不能携带密钥', lambda: rejected(changed(lambda p: p['processing'].update(api_key='example-not-a-secret'))))
check('人工锁定不能由包关闭', lambda: rejected(changed(lambda p: p['taxonomy'].update(respect_manual_locks=False))))
check('review_first 不能自动发布', lambda: rejected(changed(lambda p: p['maintenance'].update(auto_publish_kinds=['wiki']))))
check('维护候选必须保留证据', lambda: rejected(changed(lambda p: p['maintenance'].update(require_evidence=False))))
check('批准必须绑定内容 hash', lambda: rejected(changed(lambda p: p['maintenance'].update(approval_bound_to_content_hash=False))))
check('不允许包自建可执行脚本入口', lambda: rejected(changed(lambda p: p.update(execute_script='setup.sh'))))
check('路径穿越拒绝', lambda: rejected(changed(lambda p: p['taxonomy']['folders'].append({'path': '../private', 'description': ''}))))
check('绝对路径拒绝', lambda: rejected(changed(lambda p: p['taxonomy']['folders'].append({'path': '/etc', 'description': ''}))))
check('Windows 绝对路径拒绝', lambda: rejected(changed(lambda p: p['taxonomy']['folders'].append({'path': 'C:\\docs', 'description': ''}))))
check('目录规范化碰撞拒绝', lambda: rejected(changed(lambda p: p['taxonomy']['folders'].append({'path': '技术文档.', 'description': ''}))))
check('UTF-8 字节长度超过原生上限拒绝', lambda: rejected(changed(lambda p: p['taxonomy']['folders'].append({'path': '资' * 43, 'description': ''}))))
check('分类缺失父目录拒绝', lambda: rejected(changed(lambda p: p['taxonomy']['folders'].append({'path': '未知父目录/子目录', 'description': ''}))))
check('来源网址内嵌凭证拒绝', lambda: rejected(changed(lambda p: p['sources'][0].update(url='https://user:example@example.org/feed'))))
check('来源查询令牌拒绝', lambda: rejected(changed(lambda p: p['sources'][0].update(url='https://example.org/feed?token=example'))))
check('预算必须有界', lambda: rejected(changed(lambda p: p['maintenance']['budget'].update(max_model_calls=0))))


def valid_document():
    p = deepcopy(example)
    p['documents'] = [{'relative_path': '原始资料/操作手册.pdf', 'content_hash': 'a' * 64, 'folder_path': '技术文档', 'tags': ['技术说明']}]
    validate_pack(p)
    p['documents'][0]['folder_path'] = '不存在的分类'
    rejected(p)


check('有元数据的清单可用，未知分类拒绝', valid_document)


def policy_controlled():
    p = deepcopy(example)
    p['maintenance'].update(mode='policy_controlled', auto_publish_kinds=['summary'])
    validate_pack(p)
    # Accepting config syntax does not authorize production automatic publication.


check('显式策略模式可表达受控自动发布', policy_controlled)


def upstream_paths():
    assert re.fullmatch('[0-9a-f]{40}', lock['candidate_commit'])
    assert lock['candidate_tag'] == 'v0.9.1'
    assert lock['candidate_commit'] != lock['inspected_main_commit']
    for row in lock['existing_extension_targets']:
        assert row['present'] and row['kind'] in ('tree', 'blob'), row['path']
        assert re.fullmatch('[0-9a-f]{40}', row['blob_sha']), row['path']
    assert isinstance(lock['source_checkout_present'], bool)
    if lock['source_checkout_present']:
        source = BASE.parent / lock['source_directory']
        marker = json.loads((source / '.knoworder-upstream.json').read_text())
        assert marker['commit'] == lock['candidate_commit']
        assert (source / 'go.mod').is_file() and (source / 'LICENSE').is_file()
    assert lock['upstream_compiled'] is False


check('扩展目标与固定源码目录快照一致，未虚报构建状态', upstream_paths)
print(f'{count} 项设计检查通过；不包含 WeKnora 编译、模型调用、迁移、浏览器或权限集成测试。')
