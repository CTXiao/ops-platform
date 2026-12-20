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
- 外部模型只读取白名单字段：状态、摘要、错误分类、能力 ID、标准字段；禁止凭据、原始日志全文、完整配置。
- 越权写入、密钥泄漏、状态违规、历史破坏：停止，保留现场，报告 lead/human。
- 需 human 确认的动作：仓库边界变化、删除历史、`push --force`、`reset --hard`、`clean -fd`。
- 只 `git add <精确路径>`；禁止 `git add -A`、`git add .`、`git add -f`。
