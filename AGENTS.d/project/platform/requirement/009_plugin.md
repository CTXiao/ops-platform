<!--
status: proposed
owner: dev
batch: B04
labels: plugin
priority: p2
updated: 2026-12-16
source: human 2026-12-15：插件与内置统一模型，导入需校验注册；2026-12-16 确认暂无需求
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

- 文档：`extension/example`、`status/compliance.md` §1
