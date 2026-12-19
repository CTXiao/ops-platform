<!--
status: accepted
owner: dev
batch: B05
labels: deploy
priority: p2
updated: 2026-12-19
depends: —
scope: project/platform/tooling/deploy/**, project/platform/conf/**, project/platform/00_manifest.json, project/platform/Makefile
source: human 2026-12-15：离线单目录、一键注册服务；2026-12-16 确认落地时再定；2026-12-18 human 确认先做；2026-12-19 human 决定暂缓离线包
design: —
decisions: D0014, D0016
-->

# 离线部署脚本

## 目标

单目录安装、systemd 注册、启停与升级。

## 暂缓说明

2026-12-19 human 决定：目标机在 Linux 上直接 `git clone` + 构建，离线 tar 暂不做、不排期；`install.sh`/systemd unit 代码保留备用。恢复时再验 Linux systemd 与打包。

## 范围

- 包含：`tooling` 部署脚本与 `conf`。
- 不含：业务代码修改。

## 设计要点

- 安装根：`--prefix` 指定，默认 `/opt/ops-platform/{bin,platform,web,conf,data}`；`platform/` 是 `project/platform` 的运行时副本（概念 tree 的落地，不是新实体），`web/` 是前端构建产物，`data/` 不在包内。
- 包内：`bin/ops-platform`、`platform/`、`web/`、`conf/config.example.yaml`、`deploy/{install.sh,ops-platform.service,README.md}`。
- 服务：`ops-platform.service`，`ExecStart=/opt/ops-platform/bin/ops-platform -tree /opt/ops-platform/platform ...`；`-tree` 只是二进制参数名，指向部署的平台目录。
- 升级：先备份 `conf/data`，替换 `bin` 与部署脚本，`data/conf` 原地保留；失败回滚上一版本 `bin`。
- 离线：安装包自带二进制与前端静态文件，不访问网络。

## 验收

- 全新机器一次安装可启动；升级不丢 data 与 conf。

## 执行项

- [x] 离线单目录安装脚本 | owner=dev | 状态=done | 验收=全新目录一次安装后 `bin/ops-platform` 可启动，conf/data 分离
  - 证据：`sh tooling/deploy/test_install.sh` 通过；本地安装布局冒烟 `/healthz` 200、静态页与 capabilities 可读。
- [ ] systemd unit 注册与启停 | owner=dev | 状态=open | 验收=install 注册 `ops-platform.service`，start/stop/status 正常
  - 证据：unit 模板与 `install.sh --systemd-dir` 伪 systemctl 注册已覆盖；真实 systemd 未在本机验证，待 Linux 目标机。
- [x] 升级保留 data/conf | owner=dev | 状态=done | 验收=替换 bin/部署脚本后 data/conf 不变，服务可启动
  - 证据：`test_install.sh` 覆盖 data/conf 保留、备份与启动失败回滚。
- [x] 冒烟与回滚说明 | owner=dev | 状态=done | 验收=冒烟命令与回滚步骤写入 `tooling/deploy/README.md`
  - 证据：`tooling/deploy/README.md`。

## 关联

- 文档：`requirement/013_v4compliance.md`
- 决策：D0014、D0016
