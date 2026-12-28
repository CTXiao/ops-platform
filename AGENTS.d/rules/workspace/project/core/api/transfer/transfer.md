<!--
status: active
owner: lead
scope: workspace/project/core/api/transfer
enforced_by: review
updated: 2026-12-28
confirmed_by: human
-->
# 项目配置迁移包

- `core/api/transfer` 是项目配置迁移包格式与加解密的唯一 owner：版本化 Payload/Envelope、PBKDF2-HMAC-SHA256 口令派生、AES-256-GCM 认证加密、随机盐与 nonce、包大小/条数上限；前端与 store 不重复定义格式或加解密。
- 迁移范围固定：项目基本信息、手工凭据（类型、公开字段、密文字段、范围绑定引用）、网段/显式绑定；不包含自动发现凭据、对象、关系、证据、候选、基线、执行记录与 artifact。
- 口令不落日志/数据库/URL；错误不泄露敏感内容；迁移包内敏感内容只存在于加密密文，明文不得写入外层文件或日志。格式/口令/完整性校验失败统一拒绝且不写库。
- 导入提交必须由 store 事务原子完成新建或覆写；覆写保留原项目 ID，仅替换项目基本信息、全部网段与手工凭据并按冲突报告移除自动发现凭据，其他项目对象/证据/执行记录不变；仅人类确认后由 API 传入 `overwrite=true`。
