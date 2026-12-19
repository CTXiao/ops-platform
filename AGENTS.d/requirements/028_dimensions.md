<!--
status: done
owner: lead
batch: B13
labels: process, dimensions
priority: p1
updated: 2026-12-19
targets: agent, project, workspace
depends: —
scope: AGENTS.md, AGENTS.d/agent/**, AGENTS.d/workspace/**, AGENTS.d/project/rules/**, AGENTS.d/project/archive/**, AGENTS.d/workspace/archive/**, AGENTS.d/requirements/**, AGENTS.d/decisions/**, .agents/skills/**, project/platform/tooling/check/**
source: human 2026-12-19：三维统一；methods/archive 下沉到维度；raw 删除；layout 并入 AGENTS.md
design: —
decisions: D0023
-->

# 三维统一与方法/归档下沉（Phase 5）

## 问题

- `agent/project/workspace` 是平级维度，但内部结构不统一。
- `methods/`、`archive/` 是顶层混合层，应该按内容下沉。
- `layout` 与 AGENTS.md 重复；`raw` 是不断偏差的历史证据。

## 目标

- 每维统一 `rules/`；project 另有 `platform/`；archive 进各维。
- requirement/decision 方法进各自层（`requirements/method.md`、`decisions/method.md`）。
- design/change/diagnosis/workflow → `project/rules/`；roles/execution → `agent/rules/`；document/git → `workspace/rules/`。
- layout 有用规则并入 AGENTS.md §2.3；删除 layout、顶层 methods/archive、raw。

## 非目标

- 不改规则语义；不动 requirements/decisions 的 target 模型。

## 验收

- 顶层只剩 requirements、decisions、agent、project、workspace。
- 每维有 `rules/`；archive 在维度内；无 `methods/`、`archive/`、`raw/`、layout。
- active 引用可解析；`check.ps1` 全绿。

## 执行项

- [x] 下沉 methods 与 archive，建立三维 rules | owner=lead | 状态=done | 验收=顶层五目录，文件无旧路径
  - 证据：`agent/rules`、`project/rules`、`workspace/rules`；无顶层 methods/archive。
- [x] 删除 raw/layout，layout 规则并入 AGENTS.md §2.3 | owner=lead | 状态=done | 验收=AGENTS.md 有放置段，raw/layout 不存在
  - 证据：`AGENTS.md` §2.3；`raw/`、`layout.md` 已删除。
- [x] 更新 AGENTS.md、卡、决策、skill、preflight 的路径 | owner=lead | 状态=done | 验收=active 无旧路径
  - 证据：active 引用指向三维 rules；preflight archive 支持维度 archive。
- [x] 全量门禁 | owner=lead | 状态=done | 验收=check.ps1 ok
  - 证据：`check.ps1` ok；requirements=29，decisions=23。

## 关联

- 文档：`AGENTS.md` §2.3、`AGENTS.d/agent/rules/`、`AGENTS.d/project/rules/`、`AGENTS.d/workspace/rules/`
- 决策：D0023
