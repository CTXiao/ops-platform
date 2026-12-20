<!--
status: active
owner: lead
scope: workspace/git
enforced_by: review
updated: 2026-12-20
-->
# 提交

- 只 `git add <精确路径>`；禁止 `git add -A`、`git add .`。
- 一次 commit 只做一个任务或一个目录主题；不混无关输出、格式化、顺手修复。
- 重命名用 `git mv`；删除前查引用；不删他人未提交内容。
- 提交前必须通过 `project/tooling/check/check.ps1` 的全部门禁。
- 提交信息格式见 `naming.md`；规范类变更加 `Human-Confirmed: yes`。
- 提交后用 `git show --stat` 复核文件清单。
