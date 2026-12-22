<!--
status: done
owner: lead
batch: B21
labels: skills, docs, tooling
priority: p1
targets: agent, project
updated: 2026-12-19
depends: —
scope: .agents/skills/ops-build/SKILL.md, .agents/skills/ops-review/SKILL.md, .agents/skills/ops-check/SKILL.md, .agents/skills/ops-status/SKILL.md, .agents/skills/ops-deliver/SKILL.md, project/tooling/check/consistency.py, AGENTS.d/project/spec/validation.md
source: human 2026-12-19：检查工作区 skill 是否需随规则更新
design: —
decisions: D0027
-->

# skill 与规则同步

## 问题

- `ops-build` 未校验 `hold`：挂起卡（005/007/008/013）仍会被放行启动。
- `ops-review` 引用已删除的 `process/`，检查清单指向不存在的位置。
- `ops-status` 的 `--preflight` 说明未含挂起校验，`--group` 未登记在命令表。
- `ops-deliver` 未说明挂起卡在波次中的呈现与「下一张可执行」跳过规则。
- `ops-check` 只写 Windows 脚本，与 `validation.md` 的双入口不一致。
- 门禁的文档引用检查不覆盖 `.agents/skills/`，上述 `process/` 失效引用因此长期不被发现。

## 目标

- skill 与 `execution.md`、`requirements/method.md`、`roles.md` 的当前规则对齐。
- 把 `.agents/skills/**/SKILL.md` 纳入行内路径与 `§` 引用检查。

## 非目标

- 不改 skill 的命令绑定方式（仍只做执行绑定，不复制规则正文）。

## 验收

1. `ops-build` 启动检查含 `hold` 与 `status.py --preflight`。
2. `ops-review` 不再引用 `process/`，检查清单指向 `roles.md`。
3. `ops-status` 的命令表含 `--group`，`--preflight` 说明含挂起。
4. `ops-deliver` 说明挂起卡呈现与跳过规则。
5. `ops-check` 同时给出 `check.ps1` 与 `check.sh`。
6. `consistency.py` 覆盖 `.agents/skills/`；人为构造失效路径被报出。

## 执行项

- [x] `ops-build` 补 hold 与 preflight | owner=lead | 状态=done | 验收=启动检查含两项
- [x] `ops-review` 修 `process/` 失效引用 | owner=lead | 状态=done | 验收=指向 roles.md
- [x] `ops-status`/`ops-deliver` 补挂起与 `--group` | owner=lead | 状态=done | 验收=命令表与说明齐全
- [x] `ops-check` 双入口 | owner=lead | 状态=done | 验收=含 check.sh
- [x] 检查器覆盖 skills | owner=dev | 状态=done | 验收=构造坏引用被报出
- [x] 重生成 index 并跑门禁 | owner=lead | 状态=done | 验收=consistency --write 无二次 diff、check.ps1 通过

## 证据

- `consistency.py --write` → `OK requirements=37 decisions=27 designs=2`；重跑无二次 diff。
- 自测：在 `ops-check/SKILL.md` 临时写入 `AGENTS.d/ghost.md` 与 `§9.9`，检查器报出 2 条；还原后全绿。
- `ops-*` skill 路径与 `§` 引用全部可解析；`process/` 失效引用已消除。
- `check.ps1`（全量）→ `[check] ok`。

## 关联

- 决策：D0027（hold）。前置：033（hold 落地）、035（命令面）。
