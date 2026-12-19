<!--
status: done
owner: lead
batch: B25
labels: skills, commands, cleanup
priority: p2
targets: agent
updated: 2026-12-19
depends: —
scope: .agents/skills/ops-deliver, .agents/skills/ops-status/SKILL.md, AGENTS.d/agent/methods/execution.md, AGENTS.d/requirements/method.md
source: human 2026-12-19：选择方案 1，删除 /ops-deliver 并并入 ops-status --group
design: —
decisions: —
-->

# 删除 ops-deliver 并入 ops-status

## 问题

- `/ops-deliver <BNN> --plan` 全部能力等于 `status.py --group <BNN>`，属单命令薄封装。
- 同一能力已在 `ops-status` 的命令附加表中登记，存在两个入口。

## 目标

- 删除 skill 与命令面行；批次计划统一走 `ops-status --group <BNN>`。

## 非目标

- 不改 `status.py` 的 `--group` 实现与输出。

## 验收

1. `.agents/skills/` 余 5 个；`execution.md` 命令面无 `/ops-deliver`。
2. `requirements/method.md` 的分组视图改指 `ops-status --group`。
3. active 文档无 `/ops-deliver` 引用（历史卡除外）。
4. `consistency.py --write` 后 index 新鲜；`check.ps1` 全绿。

## 执行项

- [x] 删除 skill 目录 | owner=lead | 状态=done | 验收=目录不存在
- [x] 更新 `execution.md` 命令面与 `method.md` 视图 | owner=lead | 状态=done | 验收=指向 ops-status --group
- [x] `ops-status` 注明批次计划入口 | owner=lead | 状态=done | 验收=表下有一行说明
- [x] 重生成 index 并跑门禁 | owner=lead | 状态=done | 验收=consistency --write 无二次 diff、check.ps1 通过

## 证据

- `.agents/skills/` 余 5 个：ops-archive、ops-build、ops-publish、ops-review、ops-status。
- `execution.md` 命令面删除 `/ops-deliver` 行；`method.md` 视图改指 `/ops-status --group <BNN>`。
- `status.py --group B06` 输出与删除前一致（波次 [017,018]→[019]→[020]→[021]）。
- `consistency.py --write` → `OK requirements=41 decisions=27 designs=2`；重跑无二次 diff；`check.ps1` 全量 → `[check] ok`。

## 关联

- 前置：038（删 check/refresh 的同一标准）、039（skill 审计）。能力落点：`project/tooling/check/status.py --group`。
