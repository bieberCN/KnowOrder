#!/bin/bash
set -euo pipefail
root=/home/ec2-user/imaagent/KnowOrder
release=${1:?Provide an absolute frontend release html directory}
case "$release" in "$root"/.runtime/releases/*/html) ;; *) echo 'Unexpected release path' >&2; exit 1;; esac
name=$(basename "$(dirname "$release")")
case "$name" in *[!a-zA-Z0-9_-]*) echo 'Unexpected release name' >&2; exit 1;; esac
ssh -o BatchMode=yes root@121.43.245.70 "mkdir -p /srv/knoworder/releases/$name"
tar -czf - -C "$release" . | ssh root@121.43.245.70 "tar xzf - -C /srv/knoworder/releases/$name"
scp "$root/deploy/nginx.domestic.conf" root@121.43.245.70:/etc/nginx/conf.d/knoworder.conf
ssh root@121.43.245.70 "chmod -R a+rX /srv/knoworder/releases/$name; nginx -t; ln -sfn /srv/knoworder/releases/$name /srv/knoworder/current; systemctl reload nginx"
