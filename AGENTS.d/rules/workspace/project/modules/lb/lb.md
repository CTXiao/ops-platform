<!--
status: active
owner: lead
scope: workspace/project/modules/lb
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# DPVS/ESLB 负载均衡只读对象模型

- 顶层 `lb` 拥有 Load Balancer Instance、Virtual Service、Real Server/Pool Member、Health Monitor 与 Listener 对象；不接管网络设备或 OpenStack 对象。
- 静态字段：LB 类型 `dpvs|eslb`、观测版本/能力、VS 的归一地址族/协议/端口/调度摘要、RS 权重/状态摘要、健康检查类型。动态字段：实例/VS/RS 运行与健康状态；来源与观测时点必须保留。
- 来源只来自显式只读接口/统计 socket 的应答；DPVS 与 ESLB 各自声明能力和版本，不用端口猜产品，同一来源不重复建模。字段缺失、版本不支持、权限不足、超时显式 `unknown|unsupported|forbidden|unavailable|partial`。
- 禁止任何配置/控制写操作（增删改 VS/RS/Pool/监听/ACL/调度、reload/restart）；禁止读取业务会话、连接明细、TLS 私钥、抓包或业务数据。只允许状态/列表查询以及聚合健康统计。
- 输出归一对象、关系、证据；证据不含真实 VS/RS 地址、端口映射明细、会话 ID、私钥、原始应答或凭据。