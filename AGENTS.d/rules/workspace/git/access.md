<!--
status: active
owner: lead
scope: workspace/git
enforced_by: review
updated: 2026-12-25
confirmed_by: human
-->
# Git 权限

- 默认执行、无需逐次确认：`git add <精确路径>`、`commit`、`push` 自己的功能分支、`fetch`、rebase 自己的未共享分支。
- 需 human 确认：`push --force` 到共享分支、`reset --hard`、`clean -fd`、删除 tag、改写公共历史、删除他人分支。
- 禁止：提交密钥、真实凭据、生产数据、构建产物、缓存、日志。
- 禁止：用 `outputs/` 兜底源码或文档。
- 禁止：在他人未提交改动或他人分支上执行 checkout/stash/reset/强推。
- 每人使用自己的 GitHub 账号提交，禁止共享账号或代提交。
- 保护分支的绕过权限只保留给仓库管理员，且每次绕过必须在 PR 或提交信息中记录原因。
- 发现历史被破坏：停止，保留现场，报告 lead/human。
