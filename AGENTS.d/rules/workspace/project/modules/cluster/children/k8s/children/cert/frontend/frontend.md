<!--
status: active
owner: lead
scope: workspace/project/modules/cluster/children/k8s/children/cert/frontend
enforced_by: review
updated: 2026-12-22
-->
# frontend

- 预检 → 计划 → 人工确认 → 备份 → 替换 → 重启 → 验证必须按序展示。
- 未确认不得执行替换或重启；每步进度、命令输出、失败原因、回滚入口必须可见。
