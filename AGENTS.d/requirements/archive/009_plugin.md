<!--
status: dropped
owner: dev
batch: B04
labels: plugin
priority: p2
targets: project
updated: 2026-12-18
source: human 2026-12-15：插件与内置统一模型，导入需校验注册；2026-12-16 确认暂无需求；2026-12-18 human 决定暂缓并标 dropped，extension 示例由 022 移除
-->

# 插件导入与注册

## 目标

目录导入、校验、注册；失败回滚。

## 范围

- 包含：`core/plugin` 与 extension 实体。
- 不含：zip 与签名（后置）。

## 验收

- 内置与插件同一 manifest 模型都能加载。
- 导入失败不留半成品。

## 关联

- 文档：`extension/example`（由 022 移除）

## 状态说明

2026-12-18 human 决定：插件/扩展暂缓，本卡 `dropped`，不实现导入器；`extension/example` 由 022 移除。以后需要时新开卡，不复活本卡。
