#!/bin/sh
set -eu
root=/home/ec2-user/imaagent/KnowOrder
backup="$root/.runtime/backups/exams-20261212"
previous=$(cat "$backup/previous-root")
ln -s "$previous" "$root/.runtime/frontend-exams-rollback"
mv -Tf "$root/.runtime/frontend-exams-rollback" "$root/.runtime/frontend-current"
cp "$backup/compose.campus.yml" "$root/deploy/compose.campus.yml"
sudo docker --config "$root/.runtime/docker" compose -p knoworder-campus -f "$root/deploy/compose.campus.yml" up -d campus
sudo docker --config "$root/.runtime/docker" compose --project-name knoworder --project-directory "$root/weknora" --env-file "$root/.runtime/.env" -f "$root/weknora/docker-compose.yml" -f "$root/deploy/compose.local.yml" up -d --no-deps --force-recreate frontend
# Preserve new exam data; additive schema is compatible with the previous service.
