# OpenIM Server 容器化部署

一个镜像打包全部 OpenIM 二进制，`docker-compose.yaml` 编排基础设施 + 12 个服务。

## 目录结构

```
deploy/
├── Dockerfile            # 多阶段构建：golang:1.26-alpine → alpine:3.20
├── entrypoint.sh         # 通用入口：BINARY=xxx → /app/bin/xxx -i POD_INDEX -c /app/config
├── docker-compose.yaml   # 基础设施 + 12 个 OpenIM 服务
├── .env.example          # 镜像 tag / 端口变量示例
└── config/               # 配置示例（带中文注释），只读挂载到 /app/config
```

## 1. 构建镜像（linux/amd64）

构建上下文必须是**仓库根目录**：

```bash
cd <open-im-server 仓库根>
docker buildx build --platform linux/amd64 \
  -f deploy/Dockerfile \
  -t harbor.ktyy.com/medical/openim-server:v1.0.0 \
  --load .
```

> 注意：Harbor 的 token realm 是 http，`buildx --push` 会失败。
> 必须 `--load` 到本地后再 `docker push`：

```bash
docker push harbor.ktyy.com/medical/openim-server:v1.0.0
```

## 2. 启动

```bash
cd deploy
cp .env.example .env          # 可选：改镜像 tag / 端口
docker compose up -d
docker compose ps
```

首次启动顺序建议：先 `docker compose up -d mongodb redis etcd kafka minio`，
等基础设施 healthy（约 30~60 秒，MongoDB 初始化账号较慢），再 `docker compose up -d` 起业务服务。
compose 的 `depends_on` 只保证容器已启动，不保证依赖已可服务；OpenIM 自身会重试连接。

## 3. 验证

```bash
# 宿主机上：
curl -s -X POST http://127.0.0.1:10002/msg/get_server_time \
  -H 'Content-Type: application/json' -H 'operationID: check-1' -d '{}'
# 期望：HTTP 200 且 body 含 {"errCode":1001,...} 或 "header must have operationID"
# 出现 ArgsError 说明 HTTP 层与中间件链已就绪，不是故障

# 容器日志
docker compose logs -f openim-api
docker compose logs -f openim-rpc-user
```

## 4. 端口

| 服务 | 容器端口 | 宿主机默认 | 用途 |
|---|---|---|---|
| openim-api | 10002 | 10002 | HTTP API（客户端 / Chat 调用） |
| openim-msggateway | 10001 | 10001 | WebSocket 长连接 |
| mongodb | 27017 | 37017 | 数据库（调试用） |
| redis | 6379 | 16379 | 缓存 |
| etcd | 2379 / 2380 | 12379 / 12380 | 服务发现 |
| kafka | 9094(EXTERNAL) | 19094 | 消息队列（调试用） |
| minio | 9000 / 9090 | 10005 / 19090 | 对象存储 / 控制台 |

RPC 类服务（`openim-rpc-*`、`openim-push`、`openim-msgtransfer`）用 `autoSetPorts: true`
让程序自行挑选空闲端口并注册到 etcd，**不需要**在 compose 里映射端口。

## 5. 扩容

RPC 类服务可以直接 scale（每个副本会自己挑端口）：

```bash
docker compose up -d --scale openim-push=4 --scale openim-msgtransfer=4
```

`openim-api` / `openim-msggateway` 对外固定端口，多副本需要前面挂 Nginx/LB。

## 6. 与 Chat 的关系

Chat 通过外部 docker 网络 `openim` 接入本编排，连接同一个 etcd / MongoDB / Redis / MinIO，
并调用 `http://openim-api:10002`。因此：

- 本编排的网络名固定为 `openim`（`name: openim`），供 Chat 的 compose 以 `external: true` 引用；
- `share.yml` 的 `secret` 必须与 Chat 的 `share.yml.openIM.secret` 一致；
- `share.yml` 的管理员 `imAdmin` 必须与 Chat 的 `openIM.adminUserID` 一致。

## 7. 排错

| 现象 | 排查方向 |
|---|---|
| 容器反复重启 | `docker compose logs <svc>`；常见是 MongoDB/Redis 账号或地址与 `config/*.yml` 不一致 |
| API 能起、客户端连不上 | 检查 10001/10002 是否映射、防火墙、`msggateway` 日志 |
| 文件上传成功但打不开 | `config/minio.yml` 的 `externalAddress` 不是客户端可访问地址 |
| rpc 服务报 etcd 连接失败 | `config/discovery.yml` 的 `address` 应为 `etcd:2379`；etcd 容器是否 ready |
| 历史消息写不进 Mongo | Kafka `address` 必须是 `kafka:9092`（INTERNAL），不是 `localhost:19094` |
