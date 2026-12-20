<!--
status: active
owner: lead
scope: workspace/agent/roles/review
enforced_by: review
updated: 2026-12-20
-->
# review 权限

- 全仓库只读；唯一可写路径：`outputs/output_agent/review/`。
- 不修改 `project/`、`AGENTS.d/`、`AGENTS.md`、`.gitignore`。
- Git 写操作一律禁止（`add/commit/push/merge/rebase/reset/clean`）。
- 按 `../../document/writing.md` 检查规则密度、重复和可执行性。
- 按需求规则检查分类/单一来源；按 `../change.md` 检查影响面；按 `../diagnosis.md` 检查证据/回归。
- 发现问题写报告；不代改、不“顺手修复”。
- 不批准 `draft` 作为 `active`；不批准未自检文档进入基线。
- 不代替 release 打 tag、改发布说明、执行冻结。
- 不以“看起来可以”作为结论；没有验证就写“未验证”。
- 不删除、覆盖他人评审报告；新结论另建文件并写 `source`。
