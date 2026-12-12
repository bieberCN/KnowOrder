#!/usr/bin/env bash
set -euo pipefail
root=/home/ec2-user/imaagent/KnowOrder
release="$root/.runtime/releases/studio-20261212"
mkdir -p "$release/html"
previous="$(readlink -f "$root/.runtime/frontend-current")"
[[ -f "$previous/index.html" ]] || { echo 'Missing previous release'; exit 1; }
printf '%s\n' "$previous" > "$release/previous-root.txt"
tar -xzf "$root/.runtime/backups/frontend-html-before-studio-20261212.tgz" -C "$release/html"
tar -xzf /tmp/knoworder-studio-dist.tgz -C "$release/html"
tar -xzf /tmp/knoworder-studio-source.tgz -C "$root/weknora/frontend"
compose=(sudo docker --config "$root/.runtime/docker" compose --project-name knoworder --project-directory "$root/weknora" --env-file "$root/.runtime/.env" -f "$root/weknora/docker-compose.yml" -f "$root/deploy/compose.local.yml")
"${compose[@]}" config --quiet
ln -sfn "$release/html" "$root/.runtime/frontend-current"
rollback(){ ln -sfn "$previous" "$root/.runtime/frontend-current"; "${compose[@]}" up --no-build --no-deps -d --force-recreate frontend; }
if ! "${compose[@]}" up --no-build --no-deps -d --force-recreate frontend; then rollback; exit 1; fi
ready=false
for attempt in {1..15}; do
 if curl --fail --silent --max-time 5 http://127.0.0.1:18080/platform/creatChat > /tmp/knoworder-studio-served.html; then ready=true; break; fi
 sleep 2
done
if [[ "$ready" != true ]] || ! cmp "$release/html/index.html" /tmp/knoworder-studio-served.html || ! sudo docker exec KnowOrder-frontend nginx -t; then rollback; exit 1; fi
cp /tmp/knoworder-studio-dist.tgz "$release/dist.tgz"
cp /tmp/knoworder-studio-source.tgz "$release/source.tgz"
printf 'Unified teaching workspace deployed.\n'
