<!--
status: active
owner: lead
scope: workspace/project/orchestrations/cloudflow/children/blockstorageorder
enforced_by: review
updated: 2026-12-22
-->
# 块存储订单排查

- 路径固定：检索订单 → 定位卷 → 关联主机 → 查询日志 → 规则过滤 → 聚合判断 → 输出。
- 只读：禁止开通、退订、挂载、扩容。
- 规则与过滤记录必须落编排包 `rules/` 与步骤审计。
