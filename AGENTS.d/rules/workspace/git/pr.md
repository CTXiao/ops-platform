<!--
status: active
owner: lead
scope: workspace/git
enforced_by: review
updated: 2026-12-22
-->
# Pull Request

- PR 必须写清目标分支、关联需求卡号、改动路径（scope）与验证命令结果。
- PR 只做一个主题；格式化、顺手修复、无关重排必须拆到独立 PR。
- 功能 PR 目标为 `dev`；发布 PR 目标为 `main` 且来源必须是 `dev`；hotfix PR 例外见 `branch.md`。
- 评审人不得是作者本人；团队只有一人时允许 lead 自审，但必须在 PR 描述中写明“单人阶段自审”。
- 合并前必须通过 `make gate`（含 `go test`、`go vet`、`npm run build`、`consistency.py`）；失败不得合并。
- 合并方式固定 squash；合并后的提交信息遵循 `naming.md`。
- 同一路径同一时间只允许一个未合并 PR；冲突由后提交者 merge `dev` 并重跑门禁。
- PR 描述中的验证结果必须是实际命令输出摘要，禁止“应该可以”。
- 评审人只读，不改作者分支；需要改动由作者追加提交。
- 未合并 PR 超过 7 天必须关闭或说明挂起原因。
