<!--
status: active
owner: lead
scope: workspace/git
enforced_by: review
updated: 2026-12-20
-->
# 分支与回滚

- 开工：`git rev-parse --show-toplevel` 必须等于工作区根；`git status --short --branch` 记录分支、HEAD、未提交改动。
- 有非本任务改动：停止，不覆盖、不 stash、不 checkout。
- 不自行切分支、merge、rebase，任务明确要求除外。
- 回滚只 `git revert`；不删除 tag、不改写历史。
- 分支名小写，`<type>/<topic>`；不把版本号写进分支名。
