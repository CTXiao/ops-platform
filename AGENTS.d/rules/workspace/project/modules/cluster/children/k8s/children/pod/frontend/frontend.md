<!--
status: active
owner: lead
scope: workspace/project/modules/cluster/children/k8s/children/pod/frontend
enforced_by: review
updated: 2026-12-22
-->
# frontend

- 异常标签 not-ready、crashloop、restart-high 必须可见。
- 必须展示 phase、ready、restarts、node、reason、最近事件；缺失字段标明未采集。
