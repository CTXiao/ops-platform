<!--
status: active
owner: lead
scope: workspace/project/modules/cluster/children/k8s/children/pod
enforced_by: review
updated: 2026-12-22
-->
# K8s Pod

- 只读 Pod 状态；禁止 delete、exec、logs 全量落库。
- 能力 `cluster.k8s.pod.status` 的 owner 固定为本模块。
