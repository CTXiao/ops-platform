<!--
status: active
owner: lead
scope: workspace/project/orchestrations/k8s/children/certreplace
enforced_by: review
updated: 2026-12-22
-->
# 证书轮换编排

- 步骤顺序固定：检查 → 备份 → 替换 → 重启 → 验证 → 回滚；任一步失败必须停在失败点并保留证据。
- 替换与重启步骤必须 `confirm: true`；不实现替换动作本身，只调用能力。
- 输出必须有证书序列号与到期时间摘要；禁止输出私钥。
