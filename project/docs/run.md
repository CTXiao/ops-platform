# 启动与部署

## 本地开发（Windows 或 Linux 桌面）

```bash
# 1) 构建前端（只需一次，前端改动后重跑）
cd project/core/frontend && npm install && npm run build

# 2) 直接跑服务（会读模块树、建 SQLite）
cd project
go run ./core access-init -key conf/access-master.key   # 仅首次；密钥已被 .gitignore 忽略
go run ./core serve -tree . -web core/frontend/dist -db data/ops-platform.db \
  -schema core/internal/store/schema/001_init.sql -auth off
# 打开 http://127.0.0.1:8080
```

- `-auth off` 只用于本地：所有调用视为匿名，且不写鉴权审计。
- 默认 `-auth proxy`，需要反向代理注入 `X-Forwarded-User`（写操作还需 `X-Forwarded-Groups` 命中 `ops-write/ops-admin`）。
- 不传 `-db` 时用内存存储，进程退出即丢数据。

## 目标侧账密主密钥

- 接入配置中的目标侧账密使用平台内置 AES-256-GCM 加密；业务库只保存密文与公开元数据。
- 首次部署先显式初始化主密钥：`./ops-platform access-init -key conf/access-master.key`；正常启动只接受已存在的 0600 密钥文件，缺失会 fail-closed，不会自动生成。
- 密钥默认位于独立配置目录 `conf/access-master.key`，也可用 `OPS_ACCESS_KEY` 注入 base64/hex 编码的 32 字节密钥，或用 `OPS_ACCESS_KEY_FILE` 指定文件。
- 文件密钥只支持能校验 POSIX 0600 权限的 Linux/POSIX；Windows 上 `access-init` 和密钥文件加载会拒绝，必须使用 `OPS_ACCESS_KEY` 注入。
- `access-master.key` 与业务库必须分别备份且都不能入库；丢失主密钥后已保存账密不可恢复。升级或迁移时必须同时迁移该密钥文件。
- 目标侧账密不是平台用户登录凭据；平台登录仍由反向代理与现有鉴权配置负责。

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
./ops-platform access-init -key conf/access-master.key   # 仅首次部署；升级时保留原文件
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
