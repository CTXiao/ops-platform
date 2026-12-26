<!--
status: active
owner: lead
scope: workspace/project/modules/cluster/children/k8s
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# Kubernetes 集群

- 只负责集群连接、认证与共享 kubectl 客户端；对象能力在子模块。
- kubeconfig 只走文件路径或环境变量；禁止内联凭据、禁止写入日志与输出。
- 子模块必须复用本模块的 `Runner`，不得各自实现连接。
- 集群只与自身承载的服务、集群内逻辑对象（节点、负载）直连；不直连 `os`、不直连 `server`。
- `k8s_node` 是独立资产；其与宿主 OS 的对应关系是可选的上下文边，匹配不到不阻塞。
- 本模块新增只读能力 `cluster.k8s.inventory`（函数 `cluster.k8s.collect`，`side_effect=read`），拥有集群/节点/Namespace/工作负载/Pod/Service/存储对象摘要；子模块现有能力保持兼容并复用本模块 `Runner`。
- 连接只允许由模块凭据类型 `k8s_kubeconfig_readonly` 提供服务端绑定的 `kubeconfig_ref`（文件路径或 `env://NAME`）；`context/cluster_id` 优先取材料，材料未声明时可取经格式校验的调用方提示或留空。handler 必须要求合法 `project_id` 与 `credential_id`，仅通过 runtime `request.Credentials.Resolve` 取连接材料，禁止直接信任调用方裸路径/环境变量、禁止内联 YAML/Token/证书、禁止默认 localhost、禁止自动回退本机 ServiceAccount。直接 runner 注入仅限受信任内部测试构造。只读权限不足返回 `forbidden|partial`，不切账号或扩权。
- 命令只允许 `get/list`（实现可用等价 REST GET），资源白名单：集群版本/节点、namespaces、deployments、statefulsets、daemonsets、pods、services、persistentvolumes、persistentvolumeclaims、storageclasses。禁止 apply/create/delete/patch/update/scale/rollout/exec/attach/port-forward/cordon/drain/evict 及 watch/Proxy/Secret/ConfigMap 读取、Pod 日志/环境变量/exec。
- 输出静态字段（集群版本/架构/节点角色/运行时版本与静态配置）与动态字段（Ready 状态和条件、Pod 阶段/就绪/重启、PV 阶段/容量、PVC 绑定与容量请求、工作负载副本/可用副本、Service 类型/端口）分离。多版本/多架构节点按实际观测保留，不从控制面版本推断；分页 continue、超时、大小/页数上限受限。
- 401/403/部分资源禁止/超时/畸形输出返回显式状态或 `partial`，单资源失败不冒充全集群成功。证据与日志不含 kubeconfig、Token、证书、真实 UID/IP/Secret 值、Pod 日志/环境变量或原始响应。
