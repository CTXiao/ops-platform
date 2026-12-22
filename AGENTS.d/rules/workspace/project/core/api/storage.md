<!--
status: active
owner: lead
scope: workspace/project/core/api
enforced_by: review
updated: 2026-12-22
-->
# 存储契约

- 对象类型、实例、关联的公开契约在 `core/api/storage/`；模块只能依赖该契约，不得导入 `core/internal/store`。
- 模块的 `db/` 只提供 migration，由统一迁移器按依赖顺序执行；模块不得直连数据库、不得跨表查询。
- 契约方法必须覆盖类型注册、实例读写、关联读写与按类型/对象查询。
- 关联写必须带 `execution_id` 或 `audit_id`（至少一个），`action_id` 可选；类型/实例写由调用方写 `audit_log`。
- 存储实现只允许 SQLite 或本地文件；不引入外部数据库驱动。
