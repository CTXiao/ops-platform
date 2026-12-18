<!--
status: accepted
owner: dev
batch: B05
labels: deploy
priority: p2
updated: 2026-12-18
depends: —
scope: project/platform/tooling/deploy/**, project/platform/conf/**, project/platform/00_manifest.json, project/platform/Makefile
source: human 2026-12-15：离线单目录、一键注册服务；2026-12-16 确认落地时再定；2026-12-18 human 确认先做
design: —
decisions: D0014
-->

# 离线部署脚本

## 目标

单目录安装、systemd 注册、启停与升级。

## 范围

- 包含：`tooling` 部署脚本与 `conf`。
- 不含：业务代码修改。

## 设计要点

- 安装根：`--prefix` 指定，默认 `/opt/ops-platform/{bin,conf,data}`；包内只带 `bin/conf`，不带 `data`。
- 服务：`ops-platform.service`，`ExecStart=/opt/ops-platform/bin/ops-platform`，`WorkingDirectory=/opt/ops-platform`。
- 升级：先备份 `conf/data`，替换 `bin` 与部署脚本，`data/conf` 原地保留；失败回滚上一版本 `bin`。
- 离线：安装包自带二进制与前端静态文件，不访问网络。

## 验收

- 全新机器一次安装可启动；升级不丢 data 与 conf。

## 执行项

- [ ] 离线单目录安装脚本 | owner=dev | 状态=open | 验收=全新目录一次安装后 `bin/ops-platform` 可启动，conf/data 分离
- [ ] systemd unit 注册与启停 | owner=dev | 状态=open | 验收=install 注册 `ops-platform.service`，start/stop/status 正常
- [ ] 升级保留 data/conf | owner=dev | 状态=open | 验收=替换 bin/部署脚本后 data/conf 不变，服务可启动
- [ ] 冒烟与回滚说明 | owner=dev | 状态=open | 验收=冒烟命令与回滚步骤写入 `tooling/deploy/README.md`

## 关联

- 文档：`requirement/013_v4compliance.md`
- 决策：D0014
