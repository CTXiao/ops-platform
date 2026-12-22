<!--
status: active
owner: lead
scope: workspace/project/modules/cluster
enforced_by: review
updated: 2026-12-22
-->
# 集群对象

- 集群对象归本模块；K8s 由 `children/k8s` 负责，其他集群类型另立子模块。
- 对象类型固定 `cluster`；多集群以实例 ID 区分，不建多套模型。
