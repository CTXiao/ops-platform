<!--
status: active
owner: lead
scope: workspace/project/modules/openstack
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# OpenStack 只读对象模型

- 顶层 `openstack` 是 OpenStack 服务目录、区域、端点及计算/网络/负载均衡/高可用摘要的唯一 owner；对象类型使用 `openstack_` 前缀。进程线索只作能力线索，不作为已观测集群事实。
- 静态字段：服务目录、API 版本、region、观测时点。动态字段：hypervisor 资源/实例摘要、网络/端口摘要、Octavia LB 摘要、Masakari 节点/告警摘要；平台/版本/region 等公共元数据与动态状态分离。
- 认证只经模块凭据类型 `openstack_readonly` 在 runtime 边界注入：`endpoint`、`token`（预签发只读令牌，secret）、`project_id` 只能取 `request.Credentials.Resolve` 的项目绑定材料；handler 要求合法 `credential_id`，禁止入参提供/覆盖 endpoint、token、all_projects 等字段；可选入参 `project_id` 仅作一致性断言，不匹配即拒绝。当前设计不实现 POST 令牌交换，只接受预签发只读令牌。
- 所有资源与发现请求仅允许 GET（版本发现可用 GET/HEAD），禁止 POST/PUT/PATCH/DELETE 以及实例、卷、网络、LB、Masakari 的任何创建/修改/删除/迁移/恢复动作。
- `X-Project-Id`、Masakari 项目路径与归一引用必须由凭据材料中的权威绑定项目生成，禁止跨项目查询；401/403 返回显式不可用/降级，不切换账号或扩大项目范围。非管理员资源不可见时记 `unsupported|forbidden`，不推断完整清单。
- 凭据缺失/不匹配、401/403、目录或核心认证失败、超时、取消必须向 runtime 返回非 nil 分类 error（超时/取消保留 `context` 哨兵），使动作标记 failed/timeout/cancelled；部分服务 503/不支持/字段缺失可返回 `partial|degraded` 成功。分页仅在空页或显式无 next 时结束，短页不得提前宣称完整。
- 分页、超时、响应大小与并发受限；JSON 畸形或部分服务不可用输出 `partial` 与各项能力状态。未取得 API 证据的字段为 `unknown`，不以 OS 包/进程名补齐。
- 输出含对象、关系、证据；证据不含 token、认证头、密码、真实 endpoint/IP、实例用户数据或原始响应正文。