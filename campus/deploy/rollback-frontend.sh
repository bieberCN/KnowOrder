#!/bin/sh
set -eu
root=/home/ec2-user/imaagent/KnowOrder
backup="$root/.runtime/backups/campus-20261212"
previous=$(cat "$backup/previous-root")
test -f "$previous/index.html"
cp "$backup/compose.local.yml" "$root/deploy/compose.local.yml"
ln -s "$previous" "$root/.runtime/frontend-rollback"
mv -Tf "$root/.runtime/frontend-rollback" "$root/.runtime/frontend-current"
sudo docker --config "$root/.runtime/docker" compose --project-name knoworder --project-directory "$root/weknora" --env-file "$root/.runtime/.env" -f "$root/weknora/docker-compose.yml" -f "$root/deploy/compose.local.yml" up -d --no-deps --force-recreate frontend
# Keep the isolated campus database intact; rollback never deletes user work.
