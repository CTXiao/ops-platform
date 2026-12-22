# 启动与部署

## 本地开发（Windows 或 Linux 桌面）

```bash
# 1) 构建前端（只需一次，前端改动后重跑）
cd project/core/frontend && npm install && npm run build

# 2) 直接跑服务（会读模块树、建 SQLite）
cd project
go run ./core serve -tree . -web core/frontend/dist -db data/ops-platform.db \
  -schema core/internal/store/schema/001_init.sql -auth off
# 打开 http://127.0.0.1:8080
```

- `-auth off` 只用于本地：所有调用视为匿名，且不写鉴权审计。
- 默认 `-auth proxy`，需要反向代理注入 `X-Forwarded-User`（写操作还需 `X-Forwarded-Groups` 命中 `ops-write/ops-admin`）。
- 不传 `-db` 时用内存存储，进程退出即丢数据。

## 生成单目录产物

```bash
cd project
make product          # 前端 + 打包资产 + 二进制 + start.json，输出到 project/dist/
```

产物内容固定 9 项：`ops-platform(.exe)`、`start.json`、`frontend/`、`modules/`、`orchestrations/`、`packages/`、`docs/`、`001_init.sql`、`platform.json`。

## Linux 部署（目标机没有编译环境）

在 Windows/CI 上交叉编译，产出**静态** Linux 二进制（`CGO_ENABLED=0`，不依赖 glibc，目标机不需要 Go/Node/C 工具链）：

```bash
cd project
make product-linux                # 默认 amd64，输出完整 dist/
make product-linux ARCH=arm64     # ARM 服务器
```

等价原始命令：

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o dist/ops-platform ./core
```

把整个 `project/dist/` 拷到目标机即可，不需要源码、Node 或 Go。

在目标机运行：

```bash
cd /opt/ops-platform        # dist 内容复制到这里
./ops-platform build -tree . -out start.json -platform 1.0.0 -packaged
./ops-platform serve -tree . -start start.json -packaged \
  -web frontend -db data/ops-platform.db -schema 001_init.sql -addr :8080
```

- `-packaged` 表示这是编译后的产物树：`backend`、`api` 源码已编进二进制，不再要求磁盘存在。
- 未启用模块：`build ... -enable a,b` 生成子集清单，`serve -start` 只注册启用模块，能力接口同步裁剪。
- 鉴权必须放在反向代理：代理注入身份头，应用只信任该头。

## 常用命令

```bash
make index       # 重生成 requirements/index.md
make status      # 需求/执行项状态
make build       # 只编二进制到 dist/
make build-plan  # 只生成 dist/start.json
make frontend    # 只构建前端
make backend     # 本地跑服务（等同上文 serve，auth 默认 proxy）
```