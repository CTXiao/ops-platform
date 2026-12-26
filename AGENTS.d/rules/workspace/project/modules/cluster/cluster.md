<!--
status: active
owner: lead
scope: workspace/project/modules/cluster
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# 集群对象

- 集群对象归本模块；K8s 由 `children/k8s` 负责，Ceph 由 `children/ceph` 负责，其他集群类型另立子模块。
- 对象类型顶层固定 `cluster` 或带域前缀的子类型；多集群以实例 ID 区分，不建多套模型。
- 各子模块只输出自身只读观测与显式降级，不合并身份依据不同的集群；父子 ID、规则与错误命名空间遵循继承规则。