<!--
status: active
owner: lead
scope: workspace/project/core/api/access
enforced_by: review
updated: 2026-12-25
confirmed_by: human
-->
# 接入配置契约

- 目标侧凭据只归属一个 `project_id`，名称在项目内唯一；禁止跨项目读取、修改、绑定或解密。
- 明文字段只在创建/更新请求与执行解密边界出现；持久化契约只暴露 `ciphertext` 给存储实现，API 视图只返回公开字段、密钥字段名与 `has_secret`。
- 凭据类型与字段结构由已启用模块的 `extension.access.credential_types` 声明；后端投影 `module_id/module_path/version`，前端不得自建类型、字段或来源映射。
- 凭据与网段绑定必须显式；同一项目、同一凭据类型的一条范围只能绑定一条专用凭据，不做自动轮换或跨范围试错。
- 网段只接受 IPv4 与 IPv4 CIDR；无掩码按 `/32`，同类型内规范化去重，跨类型保留重叠。
- 手工配置来源固定由后端签发的 `system.access.config` 来源引用；API 请求中的来源字段不得进入持久化。
- 运行时发现凭据复用同一凭据模型，必须带可信模块来源、项目、校验状态与有效期；非复用凭据必须有过期时间。
