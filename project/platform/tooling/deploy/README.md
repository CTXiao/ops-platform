# 离线部署

单目录安装、systemd 注册、升级与回滚。部署包不包含 `data/`，升级时保留 `data/` 与 `conf/`。

> 2026-12-19 起离线包暂缓：目标机可直接 `git clone` + `make build`/`make frontend`。本目录脚本保留备用，不排期。

## 包布局

```text
ops-platform-<version>/
  bin/ops-platform
  platform/             # 部署时复制的平台目录（概念 tree 的运行时副本，不是新实体）
  web/                  # 前端构建产物
  conf/config.example.yaml
  deploy/install.sh
  deploy/ops-platform.service
  deploy/README.md
  VERSION
```

安装后默认根：`/opt/ops-platform/{bin,platform,web,conf,data,deploy}`。

> `platform/` 是 `project/platform` 在目标机上的运行时副本，只用于二进制读取 manifest、workflow 与 schema；它不是第二真相源，也不新增实体。

## 构建离线包

```sh
cd project/platform
make package
# 产物：outputs/output_project/deploy/ops-platform-0.1.0.tar.gz
```

`make package` 交叉编译 `linux/amd64` 二进制；只在本机调试时才用 `bin/ops-platform`（宿主平台）。

目标机解包后：

```sh
tar -xzf ops-platform-0.1.0.tar.gz
sudo ./ops-platform-0.1.0/deploy/install.sh --prefix /opt/ops-platform
```

## 安装参数

| 参数 | 默认 | 说明 |
|---|---|---|
| `--prefix DIR` | `/opt/ops-platform` | 安装根，必须是绝对路径 |
| `--bundle DIR` | `deploy/` 的父目录 | 包根 |
| `--systemd-dir DIR` | `/etc/systemd/system` | unit 目录 |
| `--user NAME` | `ops-platform` | 服务用户 |
| `--group NAME` | `ops-platform` | 服务组 |
| `--addr ADDR` | `:8080` | 首次安装写入 `conf/ops-platform.env` |
| `--auth MODE` | `proxy` | `proxy` 或 `off`（仅本地开发） |
| `--no-systemd` | 关 | 只铺文件，不写/启动 unit |
| `--no-start` | 关 | 写 unit 并 enable，不启动 |
| `--skip-user` | 关 | 不创建/不改属主 |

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

- 直接对新包执行 `install.sh`；脚本先备份旧 `bin/platform/web` 到 `<prefix>/.backup/<时间戳>/`，再替换。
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

## 卸载

```sh
sudo systemctl disable --now ops-platform
sudo rm -f /etc/systemd/system/ops-platform.service
sudo systemctl daemon-reload
# 确认已备份 data/ 后再删除安装根
```
