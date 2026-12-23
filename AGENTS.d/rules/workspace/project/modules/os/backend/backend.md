<!--
status: active
owner: lead
scope: workspace/project/modules/os/backend
enforced_by: review
updated: 2026-12-23
-->
# backend

- `os.inventory` 成功后必须写 os 对象：身份为去空格并小写的主机名。
- 主机名为空时不得写对象，必须在 summary 追加 not persisted 说明。
- object_type os 由本能力注册，ModuleID 固定为 os。
