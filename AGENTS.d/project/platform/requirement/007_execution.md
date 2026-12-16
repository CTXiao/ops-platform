<!--
owner: dev
batch: B04
updated: 2026-12-16
source: human 2026-12-16：合规缺口中的 workflow 执行器
-->

# 执行引擎（任务 + workflow DAG）

## 目标

按 DAG 推进 node/step，支持传参、并发、重试、失败处理与进度事件。

## 范围

- 包含：`core/runtime` 执行推进。
- 不含：采集能力与规则匹配。

## 验收

- 同步/异步/失败重试共用同一模型；执行状态复用现有 task 表。
- 单测覆盖顺序、失败、重试、并发上限。

## 关联

- 文档：`spec/task.md`、`status/compliance.md` §2 §4
- backlog：D001
