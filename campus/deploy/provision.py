#!/usr/bin/env python3
"""Prepare an isolated campus database and a private knowledge-engine principal.
Secrets stay in the ignored, mode-0600 runtime environment file; never printed.
"""
from pathlib import Path
import json,os,secrets,subprocess,urllib.request,urllib.error
root=Path('/home/ec2-user/imaagent/KnowOrder')
envfile=root/'.runtime/campus.env'
admin_id='a576491a-a6de-47b5-9f79-dffd7decfcbc'
admin_email='123456@123.com'
def sql(statement,db='postgres'):
    command=['sudo','-n','docker','exec','-i','KnowOrder-postgres','sh','-c', 'exec psql -U "$POSTGRES_USER" -d '+('"$POSTGRES_DB"' if db=='current' else db)+' -t -A -v ON_ERROR_STOP=1']
    result=subprocess.run(command,input=statement,text=True,capture_output=True)
    if result.returncode:raise SystemExit('数据库准备未完成；未输出含凭据的 SQL。')
    return result.stdout.strip()
def literal(value):return "'"+value.replace("'","''")+"'"
if sql('SELECT count(*) FROM users WHERE id='+literal(admin_id)+' AND lower(email)='+literal(admin_email)+';','current')!='1':
    raise SystemExit('管理员 ID 与邮箱不匹配，停止初始化。')
values={}
if envfile.exists():
    values=dict(line.split('=',1) for line in envfile.read_text().splitlines() if line and not line.startswith('#'))
password=values.get('CAMPUS_DATABASE_PASSWORD') or secrets.token_hex(32)
values.update({'DATABASE_URL':'postgres://knoworder_campus_api:'+password+'@KnowOrder-postgres:5432/knoworder_campus?sslmode=disable','CAMPUS_DATABASE_PASSWORD':password,'KNOWLEDGE_ENGINE_URL':'http://KnowOrder-app:8080','LISTEN_ADDR':':8091','BOOTSTRAP_ADMIN_ID':admin_id,'BOOTSTRAP_ADMIN_EMAIL':admin_email,'BOOTSTRAP_ADMIN_NAME':'demo','SCHOOL_NAME':'湘潭理工学院'})
values.setdefault('ENGINE_SERVICE_EMAIL','campus-engine-'+secrets.token_hex(8)+'@knoworder.internal')
values.setdefault('ENGINE_SERVICE_PASSWORD','Campus!A1'+secrets.token_hex(10))
if len(values['ENGINE_SERVICE_PASSWORD'])>32:values['ENGINE_SERVICE_PASSWORD']='Campus!A1'+secrets.token_hex(10)
values.setdefault('ENGINE_SERVICE_USERNAME','campus-engine-'+secrets.token_hex(6))
os.umask(0o077);envfile.parent.mkdir(parents=True,exist_ok=True)
envfile.write_text('\n'.join(k+'='+v for k,v in values.items())+'\n');envfile.chmod(0o600)
sql("SELECT 'CREATE ROLE knoworder_campus_api LOGIN PASSWORD '+".replace('+','||')+literal(literal(password))+" WHERE NOT EXISTS(SELECT 1 FROM pg_roles WHERE rolname='knoworder_campus_api')\\gexec\n")
sql("SELECT 'CREATE DATABASE knoworder_campus OWNER knoworder_campus_api' WHERE NOT EXISTS(SELECT 1 FROM pg_database WHERE datname='knoworder_campus')\\gexec\n")
def api(path,payload):
    request=urllib.request.Request('http://127.0.0.1:18080/api/v1/auth/'+path,data=json.dumps(payload).encode(),headers={'Content-Type':'application/json'})
    try:
        with urllib.request.urlopen(request,timeout=20) as r:return json.load(r)
    except urllib.error.HTTPError:return {'success':False}
credentials={'email':values['ENGINE_SERVICE_EMAIL'],'password':values['ENGINE_SERVICE_PASSWORD']}
if not api('login',credentials).get('success'):
    if not api('register',{**credentials,'username':values['ENGINE_SERVICE_USERNAME']}).get('success'):
        raise SystemExit('知识引擎服务账号尚未准备完成；凭据已安全保留，可重试。')
    if not api('login',credentials).get('success'):raise SystemExit('知识引擎服务账号登录失败。')
print('Campus database, dedicated knowledge principal and administrator binding prepared.')
