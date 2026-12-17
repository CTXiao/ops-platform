<!--
status: proposed
owner: dev
batch: B05
labels: deploy
priority: p2
updated: 2026-12-16
source: human 2026-12-15：离线单目录、一键注册服务；2026-12-16 确认落地时再定
-->

# 离线部署脚本

## 目标

单目录安装、systemd 注册、启停与升级。

## 范围

- 包含：`tooling` 部署脚本与 `conf`。
- 不含：业务代码修改。

## 验收

- 全新机器一次安装可启动；升级不丢 data 与 conf。

## 关联

- 文档：`requirement/013_v4compliance.md`
