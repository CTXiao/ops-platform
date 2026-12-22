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
