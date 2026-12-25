<!--
status: active
owner: lead
scope: workspace/project/core/api/storage
enforced_by: review
updated: 2026-12-23
-->
# storage

- UpsertAsset 在 IdentityKey 非空时按 (object_type, identity_key) 幂等：命中复用原 id 并覆盖可变字段，未命中才派生稳定 id。
- 调用方不得编造随机 ID；IdentityKey 为空时必须显式提供 id，否则报错。
- 身份字段由能力按对象类型声明，采集结果未入库时必须在摘要中说明原因。
- 只读查询用 ListAssets 按类型过滤；分页与游标在 api 层完成，存储层不解释 cursor。
- 生产存储必须经 `store.NewValidated` 包装后再注入能力与 API；未包装的裸存储不得直接写关联。
