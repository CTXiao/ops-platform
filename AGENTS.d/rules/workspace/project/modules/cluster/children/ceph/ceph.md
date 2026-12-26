<!--
status: active
owner: lead
scope: workspace/project/modules/cluster/children/ceph
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# Ceph 集群只读模型

- `cluster.ceph` 是 Ceph 集群、Monitor/Quorum、Manager、OSD、OSD Tree、PG 与 RGW 对象的唯一 owner；对象类型使用 `ceph_` 前缀，继承 `cluster` 关联。
- 集群边界由观测到的 `fsid` 决定：同一 fsid 的多次/多源观测可合并为同一 Cluster，不同 fsid 必须保持独立，进程线索或节点数不能用作合并依据。
- 静态字段：fsid 的合成或安全标识、观测时点、版本矩阵（mon/mgr/osd/rgw 可不同）。动态字段：health `OK|WARN|ERR|UNKNOWN`、quorum、各组件存在/状态、OSD 数量/up/in、device_class、PG 状态与计数、容量摘要。
- 输出层级为 Cluster → root/rack/host/osd 的观测树与关系；每个 OSD 保留所在 host、状态、权重与 device_class。字段缺失写 `unknown`，不以 0、空列表或推测补齐。
- 只允许查询命令的固定白名单：`ceph -s --format json`、`ceph versions --format json`、`ceph osd tree --format json`、`ceph osd metadata --format json`（如支持）、`ceph pg stat --format json`、`ceph df --format json`、`radosgw-admin --version`。禁止 `osd create|destroy|pg repair|scrub|pool create/set/delete|crush|mgr module|config set|daemon start/stop/restart`。
- 命令退出码为零但 stderr 有错误、JSON 畸形、权限拒绝、配置不可读、超时均为显式失败/部分成功，不把 rc=0 当成功。权限不足不换账号、不提权、不绕过 keyring。
- `project_id` 必填且格式合法，缺失在任何 runner 调用前失败。生产默认不构造宿主 CLI runner：未注入服务端绑定只读 runner 时显式返回 `target_binding_required`，不得用平台进程身份执行本机 ceph；受控注入 runner 与纯内存快照归一路径用于测试/后续目标绑定适配，不将调用方快照冒充实时采集。
- 证据只保留能力名、来源、时间与安全摘要；不读取/输出 keyring、凭据、fsid 原值、真实主机名/IP、bucket/pool 业务明细或原始大 JSON。