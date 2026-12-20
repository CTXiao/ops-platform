<!--
status: active
owner: lead
scope: workspace/project/core/store
enforced_by: validator
updated: 2026-12-20
-->
# 关联模型：资源实例

- 平台必须只有一套关联模型：概念/类型由 manifest 的 `entity` 表达；资源实例必须是 SQLite `asset` 行。
- `asset` 必须使用标准字段：`ip`、`cluster_id`、`namespace`、`pod_name`、`service_name`、`order_id`、`vendor`、`os`、`version`；`type_path` 必须指回实体 manifest 的 `path`；扩展只放 `labels_json`。
- 禁止新增 `relation`/`edge`/`graph` 一类表；需要多对多时先用标准字段或 `labels_json`，并先改本规则。
- 关联证据必须写 `artifact`、`task_step`、`audit_log`；associate 的输入、输出与规则文件路径必须写进步骤审计。
- 任何关联查询必须能从 `type_path` 回到 manifest；禁止游离实例。
- 表结构必须在 `project/core/store/schema/001_init.sql`；改模型先改本规则，再改 schema，同次做人工检查。
