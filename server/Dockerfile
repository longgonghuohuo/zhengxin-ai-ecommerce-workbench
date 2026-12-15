# syntax=docker/dockerfile:1.6
#
# Nuwa V4 Server Dockerfile
# ============================
#
# 单一镜像（~30MB）。Workflow 插件的 Code 节点已改用进程内 Go 解释器（yaegi），
# 无需 Deno / Python / Pyodide 等外部运行时，因此不再有 base / with-sandbox 之分。

FROM alpine:latest

LABEL org.opencontainers.image.title="nuwa-v4-server"
LABEL org.opencontainers.image.description="Nuwa V4 Go server"

# 腾讯云镜像加速（可去掉，不影响功能）
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.cloud.tencent.com/g' /etc/apk/repositories

ENV TZ=Asia/Shanghai
RUN apk update && apk add --no-cache tzdata ca-certificates \
    && ln -sf /usr/share/zoneinfo/$TZ /etc/localtime \
    && echo $TZ > /etc/timezone

WORKDIR /app

# 二进制 + 配置 + 资源 + 入口脚本
COPY server/server               ./server
COPY server/config.docker.yaml   ./config.docker.yaml
COPY server/resource             ./resource/
COPY server/docker-entrypoint.sh ./docker-entrypoint.sh

RUN chmod +x server docker-entrypoint.sh

EXPOSE 8888
ENTRYPOINT ["./docker-entrypoint.sh"]
