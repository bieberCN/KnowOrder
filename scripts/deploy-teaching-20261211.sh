#!/usr/bin/env bash
set -euo pipefail
root=/home/ec2-user/imaagent/KnowOrder
release="$root/.runtime/releases/teaching-20261211"
cd "$root"
mkdir -p "$release/html"
tar -xzf .runtime/backups/frontend-html-before-teaching-20261211.tgz -C "$release/html"
tar -xzf /tmp/knoworder-teaching-dist.tgz -C "$release/html"
tar -xzf /tmp/knoworder-teaching-source.tgz -C "$root/weknora/frontend"
python3 - "$root/deploy/compose.local.yml" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
line='    container_name: KnowOrder-frontend\n'
mount='    volumes:\n      - /home/ec2-user/imaagent/KnowOrder/.runtime/frontend-current:/usr/share/nginx/html:rw\n'
if '.runtime/frontend-current' not in s:
    if s.count(line)!=1: raise SystemExit('Expected one frontend service; refusing ambiguous edit.')
    s=s.replace(line,line+mount,1)
p.write_text(s)
PY
ln -sfn "$release/html" "$root/.runtime/frontend-current"
compose=(sudo docker --config "$root/.runtime/docker" compose --project-name knoworder --project-directory "$root/weknora" --env-file "$root/.runtime/.env" -f "$root/weknora/docker-compose.yml" -f "$root/deploy/compose.local.yml")
"${compose[@]}" config --quiet
rollback() {
  cp "$root/.runtime/backups/compose.local-before-teaching-20261211.yml" "$root/deploy/compose.local.yml"
  "${compose[@]}" up --no-build --no-deps -d --force-recreate frontend
}
if ! "${compose[@]}" up --no-build --no-deps -d --force-recreate frontend; then rollback; exit 1; fi
ready=false
for attempt in {1..15}; do
  if curl --fail --silent --max-time 5 http://127.0.0.1:18080/platform/teaching > /tmp/knoworder-teaching-served.html; then ready=true; break; fi
  sleep 2
done
if [[ "$ready" != true ]]; then rollback; exit 1; fi
if ! cmp "$release/html/index.html" /tmp/knoworder-teaching-served.html || ! sudo docker exec KnowOrder-frontend nginx -t; then rollback; exit 1; fi
printf 'Teaching frontend deployed.\n'
