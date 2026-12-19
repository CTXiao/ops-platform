<!--
status: dropped
owner: dev
batch: B05
labels: deploy
priority: p2
targets: workspace
updated: 2026-12-19
depends: —
scope: project/platform/tooling/deploy/**
source: human 2026-12-15：离线单目录、一键注册服务；2026-12-16 确认落地时再定；2026-12-18 human 确认先做；2026-12-19 human 决定删除 tooling/deploy
design: —
decisions: D0014, D0016, D0017
-->

# 部署脚本（systemd）

## 目标

（历史）单目录安装、systemd 注册、启停与升级。

## 范围

- 包含：`tooling/deploy` 部署脚本与 systemd unit。
- 不含：业务代码修改。

## 状态说明

2026-12-19 human 决定：部署不属于平台项目本身，删除 `project/platform/tooling/deploy`；本卡 `dropped`，不保留执行项。以后需要部署时另立交付卡，不复活本卡。

## 关联

- 文档：`requirements/013_v4compliance.md`
- 决策：D0014、D0016、D0017
