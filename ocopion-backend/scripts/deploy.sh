#!/bin/bash

# 发生错误、使用未定义变量或管道命令失败时退出
set -euo pipefail

# GitHub Actions 通过环境变量指定服务器；本地继续兼容 ~/.ssh/config 中的 name。
if [ -n "${SERVER_HOST:-}" ] && [ -n "${SERVER_USER:-}" ]; then
    DEPLOY_TARGET="${SERVER_USER}@${SERVER_HOST}"
elif [ -z "${SERVER_HOST:-}" ] && [ -z "${SERVER_USER:-}" ]; then
    DEPLOY_TARGET="${DEPLOY_TARGET:-ocopion-deploy@qyhever}" # 默认值
else
    echo "❌ SERVER_HOST 和 SERVER_USER 必须同时设置"
    exit 1
fi

# 显式指定端口时同时应用于 rsync 和 ssh；未指定时沿用 SSH 配置。
SSH_CMD=(ssh)
RSYNC_CMD=(rsync)
if [ -n "${SERVER_PORT:-}" ]; then
    if ! [[ "$SERVER_PORT" =~ ^[0-9]{1,5}$ ]] || (( 10#$SERVER_PORT < 1 || 10#$SERVER_PORT > 65535 )); then
        echo "❌ SERVER_PORT 必须是 1 到 65535 之间的整数"
        exit 1
    fi
    SSH_CMD+=(-p "$SERVER_PORT")
    RSYNC_CMD+=(-e "ssh -p $SERVER_PORT")
fi

# 获取脚本所在目录的上一级目录（项目根目录）
PROJECT_ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$PROJECT_ROOT"

export TZ="Asia/Shanghai"

echo "🚀 开始构建项目..."
echo "🎯 部署目标: $DEPLOY_TARGET"
echo "🕒 构建时区: $TZ"

# 先检查实际 SSH 用户和已加载的 unit，避免把新程序交给旧的 root 服务执行。
# 变量由远端 shell 展开。
# shellcheck disable=SC2016
"${SSH_CMD[@]}" "$DEPLOY_TARGET" 'set -eu
    test "$(id -un)" = ocopion-deploy || { echo "请使用 ocopion-deploy 登录"; exit 1; }
    test "$(systemctl show -p User --value ocopion.service)" = ocopion &&
    test "$(systemctl show -p Group --value ocopion.service)" = ocopion ||
        { echo "请先按 scripts/dep.md 安装并加载新 unit"; exit 1; }
    cd /opt/apps/ocopion-backend
    test -w . && test "$(id -gn)" = ocopion
'

# 1. 检查并创建 public 目录
if [ ! -d "public" ]; then
    echo "📂 创建 public 目录..."
    mkdir -p public
fi

# 2. 生成 meta.json
echo "📄 生成 public/meta.json..."
CURRENT_TIME=$(date '+%Y-%m-%d %H:%M:%S')
echo "{\"deployTime\": \"$CURRENT_TIME\"}" > public/meta.json

# 3. 生成 Swagger 文档
echo "📚 生成 Swagger 文档..."
# swag 会在每个扫描目录运行 go list，入口文件相对于首个目录解析。
swagger_dirs=$(go list -f '{{.Dir}}' ./internal/... | paste -sd, -)
go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -d "./cmd,$swagger_dirs" -g main.go -o ./docs

# 4. 编译项目
echo "🔨 正在编译..."
# 设置环境变量进行交叉编译（如需在本机运行可去掉这些变量，这里保留原有逻辑）
export CGO_ENABLED=0
export GOOS=linux
export GOARCH=amd64

go build -o ocopion ./cmd/main.go

echo "✅ 构建成功！"
echo "📍 输出文件: $PROJECT_ROOT/ocopion"
echo "📅 部署时间: $CURRENT_TIME"

echo "📤 开始上传文件到服务器..."
remote="$DEPLOY_TARGET:/opt/apps/ocopion-backend/"
# 仅同步文件权限，不继承构建机的用户和组。临时副本避免修改本地配置权限。
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
install -m 0750 ./ocopion "$stage/ocopion"
install -m 0640 ./internal/config/app.yml "$stage/app.yml"
if [ -z "${SERVER_HOST:-}" ]; then
    install -m 0640 ./internal/config/prod.yml "$stage/prod.yml"
else
    "${SSH_CMD[@]}" "$DEPLOY_TARGET" 'test -r /opt/apps/ocopion-backend/prod.yml'
fi

# 避免将本地目录的组写权限同步到服务器。
"${RSYNC_CMD[@]}" -rt --exclude=uploads --exclude=txt-videos --exclude=larges --exclude=chunks ./public "$remote"
"${RSYNC_CMD[@]}" -rt --delete ./docs "$remote"
"${RSYNC_CMD[@]}" -rtpz "$stage/ocopion" "$stage/"*.yml "$remote"

echo "🔄 重启并检查远程服务..."
# 变量由远端 shell 展开。
# shellcheck disable=SC2016
"${SSH_CMD[@]}" "$DEPLOY_TARGET" 'set -eu
    cd /opt/apps/ocopion-backend
    chmod -R u+rwX,g+rX,go-w public docs
    sudo -n /usr/bin/systemctl restart ocopion.service
    sleep 3
    systemctl is-active --quiet ocopion.service
    pid=$(systemctl show -p MainPID --value ocopion.service)
    test "$(stat -c %u "/proc/$pid")" = "$(id -u ocopion)"
    systemctl --no-pager status ocopion.service
'
