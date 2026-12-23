<!--
status: active
owner: lead
scope: workspace/project/modules/service/children/mysql/frontend
enforced_by: review
updated: 2026-12-22
-->
# frontend

- 多实例按 instance_id 区分，不按主机聚合。
- 连接数、慢查询缺失时标明未采集，不用 0 冒充。
