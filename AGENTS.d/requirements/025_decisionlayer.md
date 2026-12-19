<!--
status: done
owner: lead
batch: B10
labels: process, decisions
priority: p1
updated: 2026-12-19
targets: workspace, project, agent
depends: —
scope: AGENTS.d/decisions/**, AGENTS.d/agent/process/**, AGENTS.md, AGENTS.d/requirements/**, project/platform/tooling/check/**
source: human 2026-12-19：继续 Phase 2；决策也是跨维度记录，需要 target
design: —
decisions: D0020
-->

# 决策层跨维度（Phase 2）

## 问题

- 决策表原先放在 project 子目录，但 D0018 是 agent 决策、D0017 是 workspace 决策。
- 决策需要和需求一样有 target，才能看出它约束哪个维度。

## 目标

- 决策表移到 `AGENTS.d/decisions/decision.md`，增加 `target` 列；值域 `agent|project|workspace`。
- `consistency.py` 校验 target，`status.py` 输出 pending 决策的 target。
- 更新 `AGENTS.md`、方法文档、卡与 skill 的引用。

## 非目标

- 本阶段不动 methods 与 agent/workspace 真相层。
- 不把决策拆成三个表；保持全局 ID 与单表引用。

## 验收

- 旧决策路径不存在；新表含 target 列与全部历史行。
- 每行 target 合法；`consistency.py` 通过。
- `status.py` pending 决策显示 target。
- `check.ps1` 全绿。

## 执行项

- [x] 迁移决策表并补 target 列 | owner=lead | 状态=done | 验收=新路径存在，历史行全部有 target
  - 证据：`AGENTS.d/decisions/decision.md`；D0001–D0020 均有 target。
- [x] 改 consistency/status 解析与输出 | owner=dev | 状态=done | 验收=非法 target 被拒绝，status 显示 target
  - 证据：`consistency.py` 校验 target；`status.py` pending 行显示 target。
- [x] 更新 AGENTS.md、方法文档、卡与 skill 引用 | owner=lead | 状态=done | 验收=旧路径无残留
  - 证据：旧决策路径已无 active 引用。
- [x] 跑全量门禁 | owner=lead | 状态=done | 验收=check.ps1 ok
  - 证据：`check.ps1` ok；requirements=26，decisions=20。

## 关联

- 文档：`AGENTS.d/agent/process/decision.md`、`AGENTS.d/agent/process/workspace.md`
- 决策：D0020
