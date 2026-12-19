<!--
status: done
owner: lead
batch: B16
labels: process, structure
priority: p1
updated: 2026-12-19
targets: agent, project, workspace
depends: —
scope: AGENTS.md, AGENTS.d/agent/**, AGENTS.d/project/**, AGENTS.d/workspace/**, AGENTS.d/requirements/**, AGENTS.d/decisions/**
source: human 2026-12-19：spec 对应 project 开发目录；design 方法属于 agent 工作流
design: —
decisions: D0026
-->

# 方法归 agent 工作流

## 问题

- `project/methods/` 把 design/change/diagnosis/workflow 当成 project 方法，但它们实际是 agent 工作流。
- `project/spec/` 才对应 project 开发目录：naming→project 对象命名、workflow→project/flow、manifest→project 树等。

## 目标

- project 只保留 `spec/`（契约）、`design/`（当前方案）、`archive/`。
- design/change/diagnosis/workflow 方法移到 `agent/methods/`；project/methods 删除。
- 更新 AGENTS.md、卡、决策、skill 引用。

## 非目标

- 不改规则内容；不动 project/design 的方案文档。

## 验收

- `project/methods/` 不存在；`agent/methods/` 含 design/change/diagnosis/workflow/execution。
- `project/spec/` 与 `project/design/` 保留。
- `check.ps1` 全绿。

## 执行项

- [x] 方法移到 agent/methods | owner=lead | 状态=done | 验收=project/methods 不存在，agent/methods 五个方法
  - 证据：`AGENTS.d/agent/methods/`。
- [x] 更新 AGENTS.md、卡、决策、skill 引用 | owner=lead | 状态=done | 验收=active 无 project/methods
  - 证据：AGENTS.md §2.3；引用已替换。
- [x] 全量门禁 | owner=lead | 状态=done | 验收=check.ps1 ok
  - 证据：`check.ps1` ok；requirements=32。

## 关联

- 文档：`AGENTS.md` §2.3、`AGENTS.d/project/spec/`、`AGENTS.d/project/design/`
- 决策：D0026
