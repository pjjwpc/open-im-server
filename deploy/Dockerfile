# OpenIM Server 多二进制运行镜像
#
# 构建上下文必须是仓库根目录（需要 go.mod / cmd/ / pkg/）：
#   docker buildx build --platform linux/amd64 \
#     -f deploy/Dockerfile -t harbor.ktyy.com/medical/openim-server:<tag> --load .
#
# 设计要点：
#   1. 一个镜像内含全部 OpenIM 二进制，通过环境变量 BINARY 选择要启动哪一个；
#      docker-compose.yaml 里每个服务只是同一镜像的不同 BINARY，构建一次即可。
#   2. CGO_ENABLED=0 —— OpenIM 全部依赖都支持纯 Go，静态编译后可以放进 alpine，
#      同时彻底规避 go-m1cpu 之类的 cgo 平台问题。
#   3. 配置文件不打进镜像的"用户数据"里，而是由 compose 挂载 deploy/config，
#      改配置只需重启容器，不必重新构建镜像（镜像里也放了一份作为默认值/兜底）。

FROM golang:1.26-alpine AS builder

WORKDIR /src

# 静态编译；GOARCH 由 buildx 的 --platform 推导
ENV CGO_ENABLED=0 \
    GOOS=linux

RUN apk add --no-cache git ca-certificates tzdata

# 依赖下载走国内镜像：构建机直连 proxy.golang.org 很慢，GOSUMDB 校验会额外放慢数十倍
# GOTOOLCHAIN=local 禁止 go 自行下载新工具链（离线/受限网络下会卡住）
ENV GOPROXY=https://goproxy.cn,direct \
    GOSUMDB=off \
    GOTOOLCHAIN=local

# 先单独拷贝 go.mod/go.sum，命中 Docker 层缓存，改代码时不必重新下载依赖
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# 逐个编译运行态二进制（cmd/main.go 是本地全量启动器、cmd/openim-cmdutils 是工具，都不打包）
RUN set -eux; \
    mkdir -p /out/bin; \
    for pkg in \
        ./cmd/openim-api \
        ./cmd/openim-msggateway \
        ./cmd/openim-msgtransfer \
        ./cmd/openim-push \
        ./cmd/openim-crontask \
        ./cmd/openim-rpc/openim-rpc-auth \
        ./cmd/openim-rpc/openim-rpc-conversation \
        ./cmd/openim-rpc/openim-rpc-friend \
        ./cmd/openim-rpc/openim-rpc-group \
        ./cmd/openim-rpc/openim-rpc-msg \
        ./cmd/openim-rpc/openim-rpc-third \
        ./cmd/openim-rpc/openim-rpc-user \
    ; do \
        name="$(basename "$pkg")"; \
        echo ">>> building $name"; \
        go build -trimpath -ldflags "-s -w" -o "/out/bin/$name" "$pkg"; \
    done; \
    ls -lh /out/bin


FROM alpine:3.20

# ca-certificates: 访问 HTTPS（对象存储/MinIO、Casdoor 等）
# tzdata: 容器内时区为 Asia/Shanghai
# bash: OpenIM 的 tools/脚本按 bash 编写
RUN apk add --no-cache ca-certificates tzdata bash

ENV TZ=Asia/Shanghai \
    CONFIG_DIR=/app/config \
    LOG_DIR=/app/logs \
    POD_INDEX=0

WORKDIR /app

COPY --from=builder /out/bin /app/bin

# 镜像内自带一份默认配置；实际运行时由 compose 把 deploy/config 挂载到 /app/config 覆盖
COPY deploy/config /app/config
COPY deploy/entrypoint.sh /app/entrypoint.sh

RUN chmod +x /app/entrypoint.sh /app/bin/* \
    && mkdir -p /app/logs

# 由 compose 覆盖为具体服务名，例如 openim-api / openim-rpc-user
ENV BINARY=""

ENTRYPOINT ["/app/entrypoint.sh"]
