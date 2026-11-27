# OpenIM Server 配置目录

本目录是**容器化部署用的配置示例**，由仓库根 `config/` 复制而来，并按 docker 网络与
compose 里的基础设施账号做了调整，同时补充了中文注释。

运行方式：`deploy/docker-compose.yaml` 把本目录**只读**挂载到容器 `/app/config`，
所有 OpenIM 服务都用 `-c /app/config` 启动；改完配置重启对应容器即可，无需重建镜像。

## 与仓库根 config/ 的差异（部署前请按环境核对）

| 文件 | 仓库默认值 | 本示例值 | 说明 |
|---|---|---|---|
| `discovery.yml` | `etcd: [localhost:2379]` | `[etcd:2379]` | etcd 用 compose 服务名；**Chat 必须连同一个 etcd** |
| `mongodb.yml` | 本地开发地址与账号 | `[mongo:27017]`、`openIM`、`CHANGE_ME_MONGODB_PASSWORD`、`authSource: openim_v3` | 账号由 compose 中 mongodb 初始化脚本创建 |
| `redis.yml` | `[172.16.3.194:6379]`、空密码 | `[redis:6379]`、`CHANGE_ME_REDIS_PASSWORD` | 密码必须与 compose 的 `--requirepass` 一致 |
| `kafka.yml` | `[localhost:9092]` | `[kafka:9092]` | 用容器内 INTERNAL 监听器，不是 19094 |
| `minio.yml` | 本地开发账号与地址 | `CHANGE_ME_MINIO_ACCESS_KEY` / `CHANGE_ME_MINIO_SECRET_KEY` / `minio:9000`，external `http://127.0.0.1:10005` | `externalAddress` 必须改成客户端真实可访问的地址 |
| `log.yml` | `../../../../logs/`、`isStdout: false` | `/app/logs/`、`isStdout: true` | 容器内固定日志目录，并输出到 stdout 便于采集 |

其余文件（`openim-api.yml`、`openim-msggateway.yml`、`openim-*-rpc*.yml`、`openim-push.yml`、
`openim-msgtransfer.yml`、`openim-crontask.yml`、`share.yml`、`local-cache.yml`、
`notification.yml`、`webhooks.yml`、`email.tmpl`）与仓库根基本一致，保持上游默认。

## 各文件作用

| 文件 | 作用 |
|---|---|
| `discovery.yml` | 服务发现（etcd）地址与 RPC 服务名 |
| `mongodb.yml` | MongoDB 连接与账号 |
| `redis.yml` | Redis 连接与账号 |
| `kafka.yml` | Kafka 地址、topic、消费组、TLS |
| `minio.yml` | 对象存储（头像、图片、文件、语音）配置 |
| `share.yml` | 全局共享配置：API 鉴权密钥 `secret`、管理员账号、队列类型 `queue`、多端登录策略 |
| `log.yml` | 日志目录、轮转、级别、是否输出 stdout |
| `local-cache.yml` | 本地缓存（用户/群/好友/会话）topic 与容量 |
| `openim-api.yml` | HTTP API 监听端口(10002)、限流、Prometheus |
| `openim-msggateway.yml` | WebSocket 长连接端口(10001)、连接数上限、限流、熔断 |
| `openim-msgtransfer.yml` | 消息转储（Kafka→Mongo/Redis）实例配置与限流 |
| `openim-push.yml` | 推送服务；离线推送需要填 getui/fcm/jpush 与 `enable` |
| `openim-crontask.yml` | 定时任务：清理历史消息、清理过期文件 |
| `openim-rpc-*.yml` | 各 RPC 服务监听与 Prometheus；`autoSetPorts: true` 表示端口自动分配 |
| `notification.yml` | 通知/模板相关业务配置 |
| `webhooks.yml` | 事件回调（webhook）地址 |
| `email.tmpl` | 邮件通知模板 |

## 生产环境必改项

1. `share.yml` 的 `secret`：与 Chat 的 `share.yml.openIM.secret` 必须一致，且换成强随机值。
2. `minio.yml` 的 `externalAddress`：改成 `http://<对外域名或IP>:10005`（或走 HTTPS 域名）。
3. `mongodb.yml` / `redis.yml` 的 `CHANGE_ME_*`：部署前必须替换为强随机密码。
4. `openim-push.yml`：需要离线推送时填 `enable: getui|fcm|jpush` 及对应凭证。
5. `discovery.yml`：如果 etcd 开了认证，补 `username` / `password`，Chat 侧同步修改。
