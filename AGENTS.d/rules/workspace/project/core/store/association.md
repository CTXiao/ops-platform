<!--
status: active
owner: lead
scope: workspace/project/core/store
enforced_by: validator
updated: 2026-12-20
-->
# 关联模型：资源实例

- 平台只有一套关联模型：概念/类型由 manifest 的 `entity` 表达；资源实例是 SQLite `asset` 行。
- 资源实例的 `type_path` 指回实体 manifest 的 `path`；标准字段内联，扩展放 `labels_json`。
- `asset` 标准字段：`ip`、`cluster_id`、`namespace`、`pod_name`、`service_name`、`order_id`、`vendor`、`os`、`version`；类型由 `type_path` 表达，不重复存类型名。
- 关联证据：`artifact`、`task_step`、`audit_log`；associate 的输入、输出与规则文件路径写进步骤审计。
- 禁止新增 `relation`/`edge`/`graph` 一类表；需要多对多时先用标准字段或 `labels_json`，并先改本规则。
- 任何关联查询必须能从 `type_path` 回到 manifest，不允许游离实例。
- 表结构见 `project/core/store/schema/001_init.sql`；改模型先改本文件，再改 schema，同次跑门禁。
