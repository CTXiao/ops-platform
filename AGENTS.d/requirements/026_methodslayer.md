<!--
status: done
owner: lead
batch: B11
labels: process, methods
priority: p1
updated: 2026-12-19
targets: workspace, agent, project
depends: —
scope: AGENTS.d/methods/**, AGENTS.d/agent/process/**, AGENTS.md, AGENTS.d/requirements/**, AGENTS.d/decisions/**, project/platform/tooling/check/**, project/platform/spec/**
source: human 2026-12-19：继续 Phase 3；方法独立成层，不再混在 agent/process
design: —
decisions: D0021
-->

# 方法层独立（Phase 3）

> 2026-12-19 Phase 5（028）已把 methods 下沉到各维 `rules/`；本卡保留为 Phase 3 历史。

## 问题

- requirement/decision/design/change/diagnosis/workflow 是跨维度方法，却和 roles/execution 混在 `agent/process`。
- 这些方法被 agent、project、workspace 的任务共同使用，不应归到 agent 目录。

## 目标

- 六个方法文件移到 `AGENTS.d/methods/`。
- 更新 AGENTS.md、卡、决策、方法之间的引用；规则内容不改。

## 非目标

- 本阶段不动 roles/execution、document/git/workspace 的真相层位置。
- 不合并或重写方法内容。

## 验收

- `AGENTS.d/agent/process/` 不再有六个方法文件；`AGENTS.d/methods/` 六个齐全。
- active 引用全部指向 `AGENTS.d/methods/`。
- `check.ps1` 全绿。

## 执行项

- [x] 迁移六个方法文件 | owner=lead | 状态=done | 验收=旧位置不存在，新目录六个文件
  - 证据：`AGENTS.d/methods/` 六个文件；`agent/process/` 只剩 document/execution/git/roles/workspace。
- [x] 更新 AGENTS.md、卡、决策、方法引用 | owner=lead | 状态=done | 验收=active 无旧路径
  - 证据：active 引用指向 `AGENTS.d/methods/`。
- [x] 全量门禁 | owner=lead | 状态=done | 验收=check.ps1 ok
  - 证据：`check.ps1` ok；requirements=27，decisions=21。

## 关联

- 文档：`AGENTS.d/methods/`
- 决策：D0021
