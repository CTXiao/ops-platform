<!--
status: done
owner: lead
batch: B15
labels: process, structure
priority: p1
updated: 2026-12-19
targets: agent, project, workspace
depends: —
scope: AGENTS.md, AGENTS.d/agent/**, AGENTS.d/workspace/**, AGENTS.d/project/**, AGENTS.d/requirements/**, AGENTS.d/decisions/**, .agents/skills/**
source: human 2026-12-19：rules/design/spec 需要明确分工；rules 混入了方法
design: —
decisions: D0025
-->

# 规则/方法/设计/规范分工

## 问题

- `project/rules/` 里放的是 design/change/diagnosis/workflow 方法，不是约束。
- `project/rules/design.md` 与 `project/design/`、`project/rules/workflow.md` 与 `project/spec/workflow.md` 容易混淆。
- `agent/rules/execution.md`、`workspace/rules/document.md` 也是方法，不是红线。

## 目标

- `rules/`：约束/红线（角色、权限、Git）。
- `methods/`：怎么做（design/change/diagnosis/workflow/execution/document）。
- `design/`：当前方案真相。
- `spec/`：稳定契约，validator 强制。
- 方法按维度下沉：project/methods、agent/methods、workspace/methods。

## 非目标

- 不改规则/方法内容；只改归属与定义。

## 验收

- `project/rules/` 不存在；四个方法在 `project/methods/`。
- `agent/rules/` 只留 roles；`agent/methods/execution.md` 存在。
- `workspace/rules/` 只留 git；`workspace/methods/document.md` 存在。
- AGENTS.md §2.3 有四类定义；check.ps1 全绿。

## 执行项

- [x] 方法下沉到各维 methods/ | owner=lead | 状态=done | 验收=project/agent/workspace methods 齐全
  - 证据：`AGENTS.d/project/methods/`、`agent/methods/`、`workspace/methods/`。
- [x] 更新 AGENTS.md、卡、决策、skill 引用 | owner=lead | 状态=done | 验收=active 无 project/rules 旧引用
  - 证据：AGENTS.md §2.3 定义四类；引用已替换。
- [x] 全量门禁 | owner=lead | 状态=done | 验收=check.ps1 ok
  - 证据：`check.ps1` ok；requirements=31。

## 关联

- 文档：`AGENTS.md` §2.3
- 决策：D0025
