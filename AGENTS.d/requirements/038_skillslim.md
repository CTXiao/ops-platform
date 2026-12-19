<!--
status: done
owner: lead
batch: B23
labels: skills, commands, cleanup
priority: p2
targets: agent
updated: 2026-12-19
depends: —
scope: .agents/skills/ops-check, .agents/skills/ops-refresh, AGENTS.d/agent/methods/execution.md
source: human 2026-12-19：确认删除 /ops-check 与 /ops-refresh
design: —
decisions: —
-->

# 删除 ops-check 与 ops-refresh

## 问题

- `ops-check` 只是重跑门禁；`ops-build` 第 6 步与提交前规则已强制同一动作。
- `ops-refresh` 只是 `consistency.py --write`；改卡后门禁的 stale 检查会强制该动作。
- 两者从不被使用，属薄封装，增加命令面维护成本。

## 目标

- 删除两个 skill 目录与命令面两行；能力保留在原流程中。

## 非目标

- 不改门禁脚本，不改 `requirements/method.md` 的登记步骤。

## 验收

1. `.agents/skills/` 只剩 6 个 skill；`execution.md` 命令面无 `/ops-check`、`/ops-refresh`。
2. 全仓无 `ops-check`/`ops-refresh` 的 active 引用。
3. `consistency.py --write` 后 index 新鲜；`check.ps1` 全绿。

## 执行项

- [x] 删除两个 skill 目录 | owner=lead | 状态=done | 验收=目录不存在，余 6 个 skill
- [x] 更新 `execution.md` 命令面 | owner=lead | 状态=done | 验收=表内无两命令
- [x] 重生成 index 并跑门禁 | owner=lead | 状态=done | 验收=consistency --write 无二次 diff、check.ps1 通过

## 证据

- `.agents/skills/` 余 6 个：ops-archive、ops-build、ops-deliver、ops-publish、ops-review、ops-status。
- `consistency.py --write` → `OK requirements=39 decisions=27 designs=2`；重跑无二次 diff。
- active 文档无 `ops-check`/`ops-refresh` 引用（仅历史卡保留）。
- `check.ps1`（全量）→ `[check] ok`。

## 关联

- 前置：037（skill 引用全路径）。能力落点：`AGENTS.d/agent/methods/execution.md` 第 6 步、`AGENTS.d/requirements/method.md` 登记步骤。
