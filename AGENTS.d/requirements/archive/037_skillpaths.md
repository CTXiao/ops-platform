<!--
status: done
owner: lead
batch: B22
labels: skills, docs
priority: p2
targets: agent
updated: 2026-12-19
depends: —
scope: .agents/skills/ops-build/SKILL.md, .agents/skills/ops-review/SKILL.md
source: human 2026-12-19：skill 引用统一为工作区相对全路径
design: —
decisions: —
-->

# skill 引用改为全路径

## 问题

- `ops-build`、`ops-review` 用 `execution.md`、`change.md`、`diagnosis.md` 简称，跨目录时可解析性依赖上下文。
- 同类简称正是 `process/` 失效引用能混进来的原因。

## 目标

- skill 内的文档引用一律写工作区相对全路径，由 `consistency.py` 校验存在性。

## 非目标

- 不改命令绑定与步骤内容。

## 验收

1. `.agents/skills/**` 无裸 `xxx.md` 引用。
2. `consistency.py` 通过；全量门禁通过。

## 执行项

- [x] `ops-build` 简称改全路径 | owner=lead | 状态=done | 验收=无裸引用
- [x] `ops-review` 简称改全路径 | owner=lead | 状态=done | 验收=无裸引用
- [x] 重生成 index 并跑门禁 | owner=lead | 状态=done | 验收=consistency --write 无二次 diff、check.ps1 通过

## 证据

- `consistency.py --write` → `OK requirements=38 decisions=27 designs=2`；重跑无二次 diff。
- `grep "`[a-z_]+\.md`" .agents/skills` → 0 命中。
- `check.ps1`（全量）→ `[check] ok`。

## 关联

- 前置：036（skill 与规则同步）。
