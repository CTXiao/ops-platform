<!--
status: active
owner: lead
scope: workspace/project/core/api/access
enforced_by: review
updated: 2026-12-28
confirmed_by: human
-->
# 接入配置契约

- 目标侧凭据只归属一个 `project_id`。前端与手工凭据 API 不使用名称字段；后端为每条手工凭据生成项目内唯一、不可变的内部标识（`Credential.Name`，JSON 不暴露），更新保持原标识；自动发现凭据的内部名称仍由可信模块来源提供并只在后端/接维计划内部使用。禁止跨项目读取、修改、绑定或解密。
- 明文字段只在创建/更新请求与执行解密边界出现；持久化契约只暴露 `ciphertext` 给存储实现，API 视图只返回公开字段、密钥字段名与 `has_secret`。
- 凭据类型与字段结构由已启用模块的 `extension.access.credential_types` 声明；后端投影 `module_id/module_path/version`，前端不得自建类型、字段或来源映射。凭据类型 `id` 与 `title` 必须在启用模块投影中非空且全局唯一，冲突在构建/加载阶段报错；用户可见名称只取后端 `title`（短名清单见需求 106），前端不得附加 type_id 或维护本地短名映射。
- 凭据与网段绑定必须显式；同一项目、同一凭据类型的一条范围只能绑定一条专用凭据，不做自动轮换或跨范围试错。
- 网段只接受 IPv4 与 IPv4 CIDR；无掩码按 `/32`，同类型内规范化去重，跨类型保留重叠。
- 手工配置来源固定由后端签发的 `system.access.config` 来源引用；API 请求中的来源字段不得进入持久化。
- 项目配置迁移只导出 `origin=manual` 的凭据公开/密文字段及项目网段/绑定；导入必须按当前启用模块的凭据类型/字段声明校验，并以目标实例 `Cipher` 重新加密后整体事务提交；自动发现凭据不入包，不跨实例复用密文或主密钥。
- 运行时发现凭据复用同一凭据模型，必须带可信模块来源、项目、校验状态与有效期；非复用凭据必须有过期时间。
- 凭据公开元数据新增：`auth_protocol`、`transport_protocol`、`permission_level`（`readonly|operator|admin|unknown`）、`applicability`（项目内适用的模块/协议族/范围，项目始终由服务端绑定）、`readonly_status`、`last_verified_at`、`failure_category`、`verification_source`、派生 `expiry_status` 与 `auto_retry_allowed`。来源字段只由可信服务端签发。
- 只读验证状态仅四值：`unverified|readonly_usable|degraded|unavailable`。新凭据/重置材料后为 `unverified`；受控执行成功且无受限项为 `readonly_usable`，成功但有 `limitations` 为 `degraded`，任一受控执行失败为 `unavailable`；重新验证必须显式触发，不自动从失败/过期恢复。
- 失败分类固定为 `auth_failed|permission_denied|password_expired|transport_incompatible|timeout_unreachable|server_defect|unsupported|unknown`。仅 `timeout_unreachable` 可标 `auto_retry_allowed=true` 且由有限额的人工/后续计划触发；其余为 false。人工提示类别固定映射：认证失败→核对/重录凭据，权限不足→联系管理员授权，口令过期→更新口令，传输不兼容→核对协议/TLS/SSH 算法，超时→核对网络/目标状态，服务缺陷→检查目标服务，不支持→核对能力/版本，未知→人工排查。
- 验证只能由带可信 `project_id`、模块来源（模块/能力）、`execution_id`、`action_id` 与观测时点的服务端执行边界写入；不新增客户端可写验证结果的公开 API。输入只含公开枚举、受限能力列表与安全摘要，不接收/不保存原始错误消息、认证头、口令、Token 或密文原文。
- 有效期由服务端时钟派生：无到期时间为 `not_applicable`，未到期为 `valid`，到期后为 `expired`。过期凭据即使在库中保留上次 `readonly_usable`，公开投影的有效只读状态必须为 `unavailable` 且不得解密/执行；不得把过期视为可用，不自动改密或续期。
- 口令过期、认证拒绝、权限不足、传输不兼容、服务缺陷、不支持只记录/告警投影，禁止自动改密、换高权限账号、扩大项目/目标集合或循环重试。已有凭据密文格式与 AEAD 主密钥边界不变；旧记录迁移默认 `unverified|unknown`，不因旧 `validated` 标记推定只读可用。
- 公开投影另含受限能力代码列表 `limitations` 与由失败分类派生的人工处理提示类别 `remediation`；二者只来自服务端固定校验的公开代码/映射，不接收自由文本、原始错误、认证头或口令片段。
- 受控执行边界只能通过 runtime 注入的只写验证 sink 提交公开结果、凭据引用与材料版本；runtime/registry 盖章项目、模块、能力、执行与动作坐标。access 服务在未配置真实执行授权器时 fail-closed，写入前校验执行/动作/来源属于已注册且正在执行的能力，并校验结果携带的 `material_revision` 等于当前凭据材料版本；改密/重置后旧执行结果必须冲突拒绝且不得把新密文标为可用。
