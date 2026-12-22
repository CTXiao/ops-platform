<!--
status: active
owner: lead
scope: workspace/project/core/internal/store
enforced_by: review
updated: 2026-12-22
-->
# 对象模型：类型、实例、关联

- 对象模型只保留三个概念：`object_type` 类型注册表、`asset` 实例、`association` 关联。
- 对象类型由 `module.json` 的 `compatibility.object_types` 注册；B25 由调用方 `UpsertObjectType` 注册，B26 起由 builder 同步；类型名全局唯一；新增类型先注册再用。
- 实例必须是 `asset` 行，`asset.object_type` 外键指向 `object_type`；标准字段为 `ip`、`cluster_id`、`namespace`、`pod_name`、`service_name`、`order_id`、`vendor`、`os`、`version`；扩展只放 `labels_json`。
- 关联只允许 `association` 一张表：`source_id`、`target_id` 指向 `asset`，`kind` 表达关系，`evidence_json` 放证据；禁止新增 `relation`/`edge`/`graph` 等并行表。
- 关联证据必须写 `artifact`、`execution_node`、`audit_log`；`association` 必须记录 `execution_id` 或 `audit_id`（至少一个），`action_id` 可选。
- 查询必须能从 `asset.object_type` 回到已注册类型；禁止游离实例与无类型关联。
- 表结构在 `project/core/internal/store/schema/001_init.sql`；改模型先改本规则，再改 schema，同次做人工检查。
