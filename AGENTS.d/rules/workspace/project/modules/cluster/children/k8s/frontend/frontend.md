<!--
status: active
owner: lead
scope: workspace/project/modules/cluster/children/k8s/frontend
enforced_by: review
updated: 2026-12-23
-->
# frontend

- 集群卡片展示 version、node_count、status；Pod 子片段通过 `extends: cluster.k8s` 叠加。
- 子片段不得删除父必填字段；Pod 的异常标签与状态约束见 pod frontend 规则。
