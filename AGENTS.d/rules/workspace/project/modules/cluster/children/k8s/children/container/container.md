<!--
status: active
owner: lead
scope: workspace/project/modules/cluster/children/k8s/children/container
enforced_by: review
updated: 2026-12-22
-->
# K8s 容器

- 只读容器状态（ready、重启次数、镜像）；禁止 exec、attach、kill。
- 能力 `cluster.k8s.container.info` 的 owner 固定为本模块。
