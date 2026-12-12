#!/bin/sh
set -eu
root=/home/ec2-user/imaagent/KnowOrder
release="$root/.runtime/releases/campus-20261212"
backup="$root/.runtime/backups/campus-20261212"
mkdir -p "$release/html" "$backup"
if [ ! -e "$backup/compose.local.yml" ]; then
 cp "$root/deploy/compose.local.yml" "$backup/compose.local.yml"
 readlink "$root/.runtime/frontend-current" > "$backup/previous-root"
 sudo docker exec KnowOrder-frontend cat /etc/nginx/templates/default.conf.template > "$backup/nginx.template"
fi
sudo docker exec KnowOrder-campus wget -qO /dev/null http://127.0.0.1:8091/health
# Validate the complete proxy template before changing the active release.
cat > /tmp/knoworder-campus-nginx-check.sh <<'NGINX_CHECK'
set -eu
export APP_HOST=KnowOrder-app APP_PORT=8080 APP_SCHEME=http MAX_FILE_SIZE=51M MAX_SKILL_BUNDLE_SIZE=256M
envsubst '${MAX_FILE_SIZE} ${MAX_SKILL_BUNDLE_SIZE} ${APP_HOST} ${APP_PORT} ${APP_SCHEME}' < /etc/nginx/templates/default.conf.template > /etc/nginx/conf.d/default.conf
nginx -t
NGINX_CHECK
sudo docker run --rm --network knoworder_WeKnora-network \
 -v /tmp/knoworder-nginx-campus.template:/etc/nginx/templates/default.conf.template:ro \
 -v /tmp/knoworder-campus-nginx-check.sh:/tmp/check.sh:ro \
 --entrypoint /bin/sh wechatopenai/weknora-ui:v0.9.1 /tmp/check.sh
previous=$(cat "$backup/previous-root")
# Retain hashed assets for browser tabs open during the release.
cp -a "$previous/." "$release/html/"
tar --warning=no-unknown-keyword -xzf /tmp/knoworder-campus-frontend.tar.gz -C "$release/html"
cp /tmp/knoworder-nginx-campus.template "$root/.runtime/nginx-campus.template"
python3 - <<'PY'
from pathlib import Path
p=Path('/home/ec2-user/imaagent/KnowOrder/deploy/compose.local.yml')
s=p.read_text()
line='      - /home/ec2-user/imaagent/KnowOrder/.runtime/nginx-campus.template:/etc/nginx/templates/default.conf.template:ro\n'
if line not in s:
 s=s.replace('    ports: !override',line+'    ports: !override',1)
p.write_text(s)
PY
ln -s "$release/html" "$root/.runtime/frontend-next"
mv -Tf "$root/.runtime/frontend-next" "$root/.runtime/frontend-current"
compose_frontend() {
 sudo docker --config "$root/.runtime/docker" compose --project-name knoworder --project-directory "$root/weknora" --env-file "$root/.runtime/.env" -f "$root/weknora/docker-compose.yml" -f "$root/deploy/compose.local.yml" up -d --no-deps --force-recreate frontend
}
if ! compose_frontend; then
 cp "$backup/compose.local.yml" "$root/deploy/compose.local.yml"
 ln -s "$previous" "$root/.runtime/frontend-rollback"
 mv -Tf "$root/.runtime/frontend-rollback" "$root/.runtime/frontend-current"
 compose_frontend
 exit 1
fi
sudo docker exec KnowOrder-frontend nginx -t
curl --fail --silent http://127.0.0.1:18080/ >/dev/null
printf '%s\n' 'Campus frontend published; previous release and proxy configuration preserved.'
