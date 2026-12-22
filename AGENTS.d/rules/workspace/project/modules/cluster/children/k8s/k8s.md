<!--
status: active
owner: lead
scope: workspace/project/modules/cluster/children/k8s
enforced_by: review
updated: 2026-12-22
-->
# Kubernetes 集群

- 只负责集群连接、认证与共享 kubectl 客户端；对象能力在子模块。
- kubeconfig 只走文件路径或环境变量；禁止内联凭据、禁止写入日志与输出。
- 子模块必须复用本模块的 `Runner`，不得各自实现连接。
- 集群只与自身承载的服务、集群内逻辑对象（节点、负载）直连；不直连 `os`、不直连 `server`。
- `k8s_node` 是独立资产；其与宿主 OS 的对应关系是可选的上下文边，匹配不到不阻塞。
