#!/bin/sh
set -e

# Nuwa V4 Server Docker 启动脚本
# 优先级：挂载的 config.yaml > 默认的 config.docker.yaml

CONFIG_MOUNT_DIR="/app/config-mount"
CONFIG_MOUNT_FILE="$CONFIG_MOUNT_DIR/config.yaml"
CONFIG_DEFAULT_FILE="/app/config.docker.yaml"

echo "========================================"
echo "Nuwa V4 Server Starting..."
echo "========================================"

# 检查挂载目录中是否存在 config.yaml
if [ -f "$CONFIG_MOUNT_FILE" ]; then
    echo "✅ 发现挂载的配置文件: $CONFIG_MOUNT_FILE"
    echo "使用已初始化的配置文件启动..."
    exec ./server -c "$CONFIG_MOUNT_FILE"
else
    echo "⚠️  未发现挂载的配置文件，使用默认配置"
    echo "配置文件: $CONFIG_DEFAULT_FILE"
    echo ""
    echo "提示: 如需持久化配置，请通过 Web UI 初始化后，"
    echo "      配置文件将自动保存到宿主机的 config/ 目录"
    echo "========================================"
    exec ./server -c "$CONFIG_DEFAULT_FILE"
fi
