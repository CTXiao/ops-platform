# 部署脚本（备用）

> 2026-12-19 起不再产出离线 tar：目标机直接 `git clone` + `make build` / `make frontend` / `make backend`。本目录只保留 `install.sh` 与 systemd unit 作为备用，不排期。

## 安装目录

`install.sh --prefix` 默认 `/opt/ops-platform`：

- `bin/ops-platform`
- `platform/`：部署时复制的平台目录（概念 tree 的运行时副本，不是新实体）
- `web/`：前端构建产物
- `conf/`、`data/`：安装时创建，升级保留
- `deploy/`：本目录脚本与 unit

## 使用前提

`--bundle` 指向已准备好的目录，至少包含：

```text
bin/ops-platform
platform/00_manifest.json
platform/core/store/schema/001_init.sql
web/index.html
deploy/ops-platform.service
```

`install.sh` 不负责构建，只做安装、systemd 注册、升级备份与回滚。

## 认证

默认 `--auth proxy`：由反向代理认证并注入
`X-Forwarded-User` 与 `X-Forwarded-Groups`；写操作要求组 `ops-write` 或 `ops-admin`。
`--auth off` 只用于本机调试，不得放在代理后面。

## 启停与冒烟

```sh
sudo systemctl status ops-platform
sudo systemctl restart ops-platform
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS -H 'X-Forwarded-User: alice' -H 'X-Forwarded-Groups: ops-read' \
  http://127.0.0.1:8080/api/v1/capabilities
```

`/healthz` 是唯一公开路径；其余请求必须有身份头。

## 升级与回滚

- 直接对新目录执行 `install.sh`；脚本先备份旧 `bin/platform/web` 到 `<prefix>/.backup/<时间戳>/`，再替换。
- `data/` 与 `conf/` 不覆盖；已有 `conf/ops-platform.env` 会保留。
- unit 启动失败时脚本自动恢复上一份 `bin/platform/web` 并重启服务。
- 手工回滚：

```sh
sudo systemctl stop ops-platform
sudo rm -rf /opt/ops-platform/{bin,platform,web}
sudo cp -a /opt/ops-platform/.backup/<时间戳>/{bin,platform,web} /opt/ops-platform/
sudo systemctl start ops-platform
```

## 本机回归

```sh
sh tooling/deploy/test_install.sh
```

测试用临时前缀和伪 `systemctl` 覆盖：安装、升级保留 data/conf、启动失败回滚。
真实 systemd 的 start/stop/status 仍需在 Linux 目标机验收。
