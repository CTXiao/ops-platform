<!--
status: active
owner: lead
scope: workspace/project/modules/net
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# 网络设备域只读模型

- 顶层 `net` 是网络设备及其层级对象、厂商方言、能力声明与证据的唯一 owner；被管对象类型使用 `net_` 前缀，不在 `system` 或 `os` 内复制对象模型。
- 身份由实际应答归一：`vendor`、`product_family`、`model`、`software_version`、可选 `patch`/`serial`、`role`、`observed_at`、`source`。文档品牌、型号和角色不是事实；无法识别的应答返回 `unknown`，不猜测。
- 对象层级：设备 → 机箱/槽位/板卡（仅证据存在时）→ 物理/逻辑接口与聚合接口 → VLAN/路由/邻居/告警/资源摘要。对象 ID 稳定且只用归一字段或合成夹具标识。
- 厂商方言：`huawei`/`h3c` 使用 `display` 系，`zte`/`ruijie`/`dptech` 使用 `show` 系。实际方言按应答证据选择，不按输入标签强认厂商。
- 只读能力族固定为：身份与版本、设备/板卡、接口、聚合、LLDP 邻居、路由摘要、告警摘要、CPU/内存摘要。每个能力结果只能是 `available`、`unsupported`、`forbidden`、`timeout`、`malformed`、`unknown`，单项不支持不拖垮整机结果。
- 命令只允许静态白名单中的查询动词和只读子句；禁止 `system-view`、`configure`、`commit`、`save`、`undo`、`reset`、`clear`、`reboot`、`shutdown`、账号/ACL/配置修改。禁止交互式分页继续或自动切换设备。
- 输出信封固定含 `status`、`observed_at`、`objects`、`relations`、`evidence`、`capabilities`。evidence 只存能力名、合成/观测来源、时间与安全摘要，不存原始屏幕输出、地址、主机名、序列号或凭据。
- 凭据引用复用 `system` 投影的 `network_device` 类型；本模块不重复声明凭据类型，不接受内联口令，失败不换账号、不跨目标重试。