<!--
status: done
owner: lead
batch: B19
labels: cleanup, docs, structure
priority: p1
targets: agent, workspace, project
updated: 2026-12-19
depends: —
scope: .gitignore, AGENTS.md, AGENTS.d/agent/rules/roles.md, AGENTS.d/workspace/methods/document.md, AGENTS.d/workspace/rules/git.md, AGENTS.d/workspace/archive/rule_history.md, AGENTS.d/project/archive/hard_rules.md, AGENTS.d/project/archive/v4_landing_plan.md, AGENTS.d/project/spec/manifest.md, AGENTS.d/project/spec/naming.md, project/module/network/abc, project/tooling/validator/example, project/core/registry/loader_test.go
source: human 2026-12-19：继续第三批（卫生清理、去重与死内容）
design: —
decisions: D0023
-->

# 卫生清理与规则去重

## 问题

- `.gitignore` 与 `git.md` 仍保留 `raw/` 例外，`raw` 目录已删除。
- archived 的 `superseded_by` 指向 `AGENTS.d/project/requirement/`（应为 `requirements/`）；`hard_rules.md` 说明指向已删除的 `agent/spec/`。
- `rule_history.md` 同时写“已冻结、不再追加”和“规则废弃时追加一行”。
- `naming.md` 两条断言不实：`AGENTS.d` 不是唯一带点目录（还有 `.agents`）；分类不由子目录表达（requirements 是平铺 NNN）。
- `manifest.md` 与 `naming.md` 有 4 行逐字重复；`AGENTS.md` §2.2 与 roles.md 帽子段近似重复；Git 红线 6+ 处副本。
- `project/` 根布局只记在 029 卡；`roles.md` 的“只允许模块目录”与实际 `conf/data/bin` 不符；`manifest.md` 未登记 support/runtime 节点。
- `spec/` 被描述为“validator 强制”，但 `validation.md`、`scaffold.md` 是工具/门禁指南。
- `module/network/abc`（假厂商示例）与 `tooling/validator/example` 无任何代码/文档引用。

## 目标

- 清 `raw` 残留，修 archived 指针与 `rule_history` 矛盾。
- 去重：命名规则收敛到 `naming.md`；帽子细则收敛到 `roles.md`；入口保留红线摘要并在 document.md 声明摘要例外。
- 登记 `project/` 根布局与 support/runtime 节点，修正 `spec/` 表述。
- 删除无引用示例资产。

## 非目标

- 不搬 `spec/` 文件，不重构 Git 红线正文（入口摘要保留，细则仍在 `git.md`）。

## 验收

1. `.gitignore` 与 `git.md` 无 `raw/` 例外；`rule_history.md` 只有“不再追加”。
2. archived 的 `superseded_by` 指向 `AGENTS.d/requirements/013_v4compliance.md`；`hard_rules.md` 不再指向 `agent/spec/`。
3. `manifest.md` 命名段只引用 `naming.md`；`AGENTS.md` §2.2 压为 3 条。
4. `AGENTS.md` §2.3 登记 `project/` 根布局；`roles.md` 引用；`manifest.md` 登记 support/runtime 节点。
5. `project/module/network/abc` 与 `project/tooling/validator/example` 不存在；validator manifests=25。
6. `consistency.py --write` 后 index 新鲜；`check.ps1` 全绿。

## 执行项

- [x] 清 `.gitignore`/`git.md` 的 raw 残留 | owner=lead | 状态=done | 验收=无 raw 例外
- [x] 修 archived 指针与 `rule_history` 矛盾 | owner=lead | 状态=done | 验收=指针指向 requirements，无追加说明
- [x] `manifest.md`/`naming.md` 去重与断言修正 | owner=lead | 状态=done | 验收=命名段只引用，断言符合实际
- [x] `AGENTS.md`/`roles.md`/`document.md` 收敛与根登记 | owner=lead | 状态=done | 验收=§2.2 三条、根布局在 §2.3 登记并被 roles 引用、摘要例外成文
- [x] 删除 abc 与 validator/example | owner=dev | 状态=done | 验收=目录不存在，validator=25
- [x] 重生成 index 并跑门禁 | owner=lead | 状态=done | 验收=consistency --write 无二次 diff、check.ps1 通过

## 证据

- `validate.py --root project` → `OK manifests=25 features=8 workflows=2`（删除两个示例后）。
- `consistency.py --write` → `OK requirements=35 decisions=27 designs=2`；重跑无二次 diff。
- `check.ps1` 全量 → `[check] ok`（go test/build、npm build 通过）。
- `.gitignore`、`git.md` 无 `raw`；archived 的 `superseded_by` 指向 `AGENTS.d/requirements/013_v4compliance.md`；`rule_history.md` 已删追加说明。
- `loader_test.go` 的 feature 计数随示例删除从 9 更新为 8；`go test ./...` 通过。

## 关联

- 决策：D0023（删除 raw）、D0026（spec 归属）。
