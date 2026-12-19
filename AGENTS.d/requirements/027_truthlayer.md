<!--
status: done
owner: lead
batch: B12
labels: process, truth
priority: p1
updated: 2026-12-19
targets: agent, workspace
depends: —
scope: AGENTS.d/agent/**, AGENTS.d/workspace/**, AGENTS.md, AGENTS.d/requirements/**, AGENTS.d/decisions/**, .agents/skills/**, project/platform/tooling/check/**
source: human 2026-12-19：继续 Phase 4；roles/execution 归 agent，document/git/layout 归 workspace
design: —
decisions: D0022
-->

# 真相层分层（Phase 4）

## 问题

- `roles.md`/`execution.md` 是 agent 自身规则，却放在 `agent/process/`。
- `document.md`/`git.md`/`workspace.md` 是工作区治理，却和 agent 规则混在一起。

## 目标

- `agent/` 只放 roles/execution；`workspace/` 放 layout/document/git。
- 删除 `agent/process/`；更新所有引用。

## 非目标

- 不改规则内容；不动 requirements/decisions/methods。

## 验收

- `AGENTS.d/agent/process/` 不存在。
- `AGENTS.d/agent/{roles,execution}.md`、`AGENTS.d/workspace/{layout,document,git}.md` 存在。
- active 引用无旧路径；`check.ps1` 全绿。

## 执行项

- [x] 迁移 roles/execution 与 document/git/layout | owner=lead | 状态=done | 验收=旧目录不存在，新文件齐全
  - 证据：`AGENTS.d/agent/{roles,execution}.md`、`AGENTS.d/workspace/{layout,document,git}.md`。
- [x] 更新 AGENTS.md、卡、决策、skill 引用 | owner=lead | 状态=done | 验收=active 无旧路径
  - 证据：active 引用指向 agent/workspace；旧 `agent/process/` 已删除。
- [x] 全量门禁 | owner=lead | 状态=done | 验收=check.ps1 ok
  - 证据：`check.ps1` ok；requirements=28，decisions=22。

## 关联

- 文档：`AGENTS.d/agent/`、`AGENTS.d/workspace/`
- 决策：D0022
