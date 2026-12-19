<!--
status: done
owner: lead
batch: B09
labels: process, requirements
priority: p1
updated: 2026-12-19
targets: workspace, project, agent
depends: —
scope: AGENTS.d/requirements/**, AGENTS.d/agent/process/**, AGENTS.md, .agents/skills/ops-*/SKILL.md, project/platform/tooling/**
source: human 2026-12-19：需求是跨维度变更入口；agent/workspace 的变更也是需求，先迁需求层
design: —
decisions: D0019
-->

# 跨维度需求入口（Phase 1）

## 问题

- 需求卡原先放在 project 子目录，把“需求”误当成 project 的子目录。
- 023 角色帽子化是 agent 需求、011 部署是 workspace 需求，却都挂在 project 需求下。
- `consistency.py`、`scaffold.py`、`status.py` 硬编码旧路径，必须先改工具链再迁移。

## 目标

- 需求统一放 `AGENTS.d/requirements/`；卡头增加 `targets:`，值域 `agent|project|workspace`。
- 主 target 在前；index 按主 target 分组，多 target 卡在主表可见。
- 更新 scaffold、consistency、status、preflight、skills、AGENTS.md 的路径与校验。

## 非目标

- 本阶段不动 decision、methods、agent/workspace 真相层；后续分阶段迁移。
- 不改需求状态机、batch 分组与执行项语义。

## 验收

- 旧需求目录不存在；`AGENTS.d/requirements/` 含全部卡与生成 index。
- 每张卡至少一个 `targets`；非法值被 consistency 拒绝。
- `scaffold req` 生成到新目录并带 `targets`；`status --preflight` 仍可读卡。
- `check.ps1` 全绿。

## 执行项

- [x] 迁移需求目录与 24 张卡 | owner=lead | 状态=done | 验收=旧目录不存在，卡与 index 可读
  - 证据：`AGENTS.d/requirements/`；旧目录已删除。
- [x] 卡头补 targets 并更新 index | owner=lead | 状态=done | 验收=每卡至少一个 target，index 有维度列与分组
  - 证据：25 张卡均有 targets；index 的「维度」段按主 target 分组。
- [x] 改工具链与引用（scaffold/consistency/status/preflight/skills/AGENTS.md） | owner=dev | 状态=done | 验收=make index/check 通过，旧路径无残留
  - 证据：`scaffold req` 冒烟带 `targets`；`consistency.py`/引用已更新。
- [x] 跑全量门禁 | owner=lead | 状态=done | 验收=check.ps1 ok
  - 证据：`check.ps1` ok；requirements=25，decisions=19。

## 关联

- 文档：`AGENTS.d/agent/process/requirement.md`、`AGENTS.d/agent/process/workspace.md`
- 决策：D0019
