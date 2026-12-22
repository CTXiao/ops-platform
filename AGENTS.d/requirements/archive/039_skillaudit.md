<!--
status: done
owner: lead
batch: B24
labels: skills, docs, cleanup
priority: p2
targets: agent
updated: 2026-12-19
depends: —
scope: .agents/skills/ops-build/SKILL.md, .agents/skills/ops-review/SKILL.md, .agents/skills/ops-archive/SKILL.md, .agents/skills/ops-status/SKILL.md, AGENTS.d/agent/methods/execution.md
source: human 2026-12-19：审计剩余 6 个 skill 的冗余、无用与错误信息
design: —
decisions: —
-->

# skill 审计与瘦身

## 问题

- `ops-build` 声明“不复制 execution.md 步骤”，实际把启动、门禁、勾选、交付四段都复述了一遍。
- `ops-review` 只接受需求号，但 `execution.md` 命令面允许“需求号/commit”；且缺停止条件。
- `ops-archive` 写“跑 consistency/validator”，未给可执行命令。
- `execution.md` 步骤 3 未含 `hold`，与 `requirements/method.md` 的准入规则不一致。
- `ops-status` 未说明输出首行含分支与脏文件数。

## 目标

- skill 只保留本命令特有约束，公共步骤引用 `execution.md`。
- 修正与命令面、方法文档不一致的表述。

## 非目标

- 不删除 `ops-status`/`ops-deliver`（是否删除由 human 另定）。

## 验收

1. `ops-build` 不再复述 execution.md 的步骤 6/7/8。
2. `ops-review` 输入含 commit，且有停止条件。
3. `execution.md` 步骤 3 含 `hold`。
4. `consistency.py --write` 后 index 新鲜；`check.ps1` 全绿。

## 执行项

- [x] `ops-build` 去重 | owner=lead | 状态=done | 验收=不复述步骤
- [x] `ops-review` 输入与停止条件 | owner=lead | 状态=done | 验收=含 commit 与停止段
- [x] `ops-archive`/`ops-status` 表述修正 | owner=lead | 状态=done | 验收=命令可执行、输出段说明完整
- [x] `execution.md` 步骤 3 补 hold | owner=lead | 状态=done | 验收=与 method.md 一致
- [x] 重生成 index 并跑门禁 | owner=lead | 状态=done | 验收=consistency --write 无二次 diff、check.ps1 通过

## 证据

- `ops-build` 从 38 行减到 23 行，删除对 `execution.md` 步骤 6/7/8 的复述。
- `execution.md` 步骤 3 与 `requirements/method.md` 的准入一致（含 `hold`）。
- `consistency.py --write` → `OK requirements=40 decisions=27 designs=2`；重跑无二次 diff。
- `check.ps1`（全量）→ `[check] ok`。

## 关联

- 前置：036（skill 同步）、037（全路径）、038（删除两个薄封装）。
