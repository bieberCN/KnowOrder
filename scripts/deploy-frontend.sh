#!/bin/bash
# KnowOrder 前端部署:构建产物切上线(软链 + 前端容器重建,一体完成)
# 用法: bash deploy-frontend.sh <release-name>
set -e
cd "$(dirname "$0")/.."

NAME="${1:?用法: deploy-frontend.sh <release-name>}"
DKC=/home/ec2-user/imaagent/KnowOrder/.runtime/docker/cli-plugins/docker-compose

mkdir -p ".runtime/releases/$NAME"
cp -r weknora/frontend/dist ".runtime/releases/$NAME/html"
ln -sfn "/home/ec2-user/imaagent/KnowOrder/.runtime/releases/$NAME/html" .runtime/frontend-current

# 关键:软链切换后必须重建前端容器,否则 nginx 继续挂载旧 inode(资源 404/半屏)
cd weknora
sudo docker rm -f KnowOrder-frontend || true
sudo "$DKC" -p knoworder -f docker-compose.yml -f ../deploy/compose.local.yml up -d --no-deps frontend

sleep 6
echo "部署完成: $NAME"
curl -s -o /dev/null -w "首页 HTTP %{http_code}\n" http://127.0.0.1:18080/
