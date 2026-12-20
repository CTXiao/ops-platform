<!--
status: accepted
owner: dev
batch: B04
labels: runtime
priority: p0
targets: project
updated: 2026-12-19
hold: D0015
source: human 2026-12-16：合规缺口中的 workflow 执行器
decisions: D0015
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

## 暂缓说明

2026-12-18 human 决定：暂缓，不排期。007 是 005 的前置，005 也暂缓，因此不单独启动；恢复时先确认 005 的范围与 lab。

## 执行项

- [ ] 执行引擎（任务 + workflow DAG） | owner=dev | 状态=open | 验收=单测覆盖顺序、失败、重试、并发上限
  - 分类：feature（`core/runtime` 新增 `execute`）。
  - 复用：`Task/Node/Step`、状态八态、SSE、`core/store` 持久化；不新增 workflow 执行器目录与 `workflow_task` 表。
  - 反例：同步、异步、失败重试三种步骤与无 workflow 任务共用同一推进器。

## 关联

- 文档：`AGENTS.d/rules/workspace/project/core/runtime/task.md`
