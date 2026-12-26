<!--
status: active
owner: lead
scope: workspace/project/modules/service/children/redis
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# Redis 只读对象模型

- `service.redis` 是 Redis 实例、哨兵、主从与原生 Cluster 拓扑的唯一 owner，继承 `service` 的对象与关联边界；对象类型使用 `redis_` 前缀。
- 静态字段：实例标识（合成或归一 target）、部署模式 `sentinel|standalone|cluster`、观测时点。动态字段每次观测覆盖，不写回静态声明。
- 节点角色固定为 `sentinel|master|replica|unknown`。哨兵模式输出每个哨兵实例、其观察到的 master/replica 集合、`quorum`、其他哨兵数；主从连接输出 `role`、`master_link_status`、复制偏移与只读状态等结构化摘要。
- Cluster 模式输出 `cluster_state`、已知/可用节点数、`cluster_size`、已分配/可用槽数、master/replica 角色与节点关联；仅按当前只读应答建立关系，文档或端口不用于猜角色。
- 允许命令仅限固定白名单：`AUTH`（只在认证边界，不落输出）、`PING`、`ROLE`、`INFO` 的 server/replication/keyspace/cluster 段、`SENTINEL sentinels|master|replicas|get-master-addr-by-name` 的只读查询、`CLUSTER INFO|CLUSTER NODES`。禁止写命令以及 `KEYS`、`SCAN`、`MONITOR`、`SLOWLOG`、`EVAL`、`CONFIG SET`、`SENTINEL SET`、`FAILOVER` 等读取业务数据或改状态的命令。
- keyspace 只返回库编号、键计数、带过期计数等统计，不读键名、不读值。认证失败返回显式 `unavailable/auth_failed` 并停止，不尝试其他密码或目标。
- 输出含对象、关系与证据；证据不含口令、原始应答或真实地址。缺失字段、未知模式、超时与不支持分别显式降级，不补默认零值冒充观测。