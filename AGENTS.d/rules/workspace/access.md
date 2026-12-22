<!--
status: active
owner: lead
scope: workspace
enforced_by: review
updated: 2026-12-20
-->
# 访问与安全

- 不写密钥、真实凭据、生产数据；示例只用占位符。
- 凭据只允许引用：`vault://`、`env://`、`secret://`、`ref://`；禁止明文。
- 越权写入、密钥泄漏、状态违规、历史破坏：停止，保留现场，报告 lead/human。
