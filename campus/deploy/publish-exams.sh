#!/bin/sh
set -eu
root=/home/ec2-user/imaagent/KnowOrder
backup="$root/.runtime/backups/exams-20261212"
release="$root/.runtime/releases/${RELEASE_NAME:-exams-20261212}"
mkdir -p "$backup" "$release/html" "$root/.runtime/exams-image"
if [ ! -f "$backup/compose.campus.yml" ]; then
 cp "$root/deploy/compose.campus.yml" "$backup/compose.campus.yml"
 readlink "$root/.runtime/frontend-current" > "$backup/previous-root"
 sudo docker exec KnowOrder-postgres sh -c 'exec pg_dump -U "$POSTGRES_USER" -d knoworder_campus -Fc' > "$backup/campus.pgdump"
 chmod 600 "$backup/campus.pgdump"
fi
tar --warning=no-unknown-keyword -xzf /tmp/knoworder-exams-image.tar.gz -C "$root/.runtime/exams-image"
sudo docker build --network=none -t knoworder-campus:exams-20261212 "$root/.runtime/exams-image"
sed -i 's/knoworder-campus:foundation-20261212/knoworder-campus:exams-20261212/' "$root/deploy/compose.campus.yml"
sudo docker --config "$root/.runtime/docker" compose -p knoworder-campus -f "$root/deploy/compose.campus.yml" up -d --no-deps campus
ready=0
for attempt in 1 2 3 4 5; do
 if sudo docker exec KnowOrder-campus wget -qO /dev/null http://127.0.0.1:8091/health; then ready=1;break;fi
 sleep 2
done
if [ "$ready" != 1 ]; then
 cp "$backup/compose.campus.yml" "$root/deploy/compose.campus.yml"
 sudo docker --config "$root/.runtime/docker" compose -p knoworder-campus -f "$root/deploy/compose.campus.yml" up -d campus
 exit 1
fi
previous=$(cat "$backup/previous-root")
current=$(readlink "$root/.runtime/frontend-current")
if [ "$current" != "$release/html" ]; then cp -a "$current/." "$release/html/"; fi
tar --warning=no-unknown-keyword -xzf /tmp/knoworder-exams-frontend.tar.gz -C "$release/html"
ln -s "$release/html" "$root/.runtime/frontend-exams-next"
mv -Tf "$root/.runtime/frontend-exams-next" "$root/.runtime/frontend-current"
sudo docker --config "$root/.runtime/docker" compose --project-name knoworder --project-directory "$root/weknora" --env-file "$root/.runtime/.env" -f "$root/weknora/docker-compose.yml" -f "$root/deploy/compose.local.yml" up -d --no-deps --force-recreate frontend
sudo docker exec KnowOrder-frontend nginx -t
curl -fsS http://127.0.0.1:18080/ >/dev/null
printf '%s\n' 'Examination release published; database and previous release preserved.'
