<!--
status: active
owner: lead
scope: workspace/git
enforced_by: review
updated: 2026-12-20
-->
# Git 权限

- 需 human 确认：`push --force`、`reset --hard`、`clean -fd`、删除 tag、改写公共历史。
- 禁止：提交密钥、真实凭据、生产数据、构建产物、缓存、日志。
- 禁止：用 `outputs/` 兜底源码或文档。
- 禁止：在他人未提交改动上执行 checkout/stash/reset。
- 发现历史被破坏：停止，保留现场，报告 lead/human。
