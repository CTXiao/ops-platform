<!--
status: active
owner: lead
scope: workspace/project/modules/storage
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# 融合存储只读对象模型

- 顶层 `storage` 是 GlusterFS 集群、Export、Share 与 CTDB 状态等融合存储组件的唯一 owner；对象类型使用 `storage_` 前缀，不接管 Ceph、OS 磁盘或块设备对象。
- 对象层级：Gluster Cluster/Peer → Volume/Brick；NFS-Ganesha Export、Samba Share、CTDB 节点作为同域关联对象。静态字段为组件类型/版本/配置摘要，动态字段为状态。
- 只读观测字段：平台/发布版本、Peer 状态与 quorum、Volume 类型/状态/副本或分散摘要、Brick 数量与状态摘要、CTDB 节点角色/状态、Export/Share 是否存在与协议。接口/权限不足无法证实的字段记为 `unknown|forbidden|unsupported`，不从进程名推断集群成员。
- 只允许状态/列表查询的固定只读接口：Gluster peer/volume/pool list（只读）、CTDB status/nodestatus、Ganesha 导出列表只读、Samba 状态共享只读。禁止创建/删除/停止/扩展/替换/重平衡 Volume、Brick、Pool、CTDB/Samba/Ganesha/Gluster 服务，不执行 heal 或写业务文件。
- 集群身份只由只读应答（如 peer UUID/集群标识）建立；不可达节点只降低覆盖度或标 `partial|unavailable`，不猜成员。
- 输出归一对象、关系、证据；不保存真实主机名/IP、业务路径、客户端地址、密钥、原始配置或客户端业务数据。