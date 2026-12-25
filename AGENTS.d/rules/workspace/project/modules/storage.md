<!--
status: active
owner: lead
scope: workspace/project/modules
enforced_by: review
updated: 2026-12-22
-->
# 模块存储边界

- 模块只声明 `module.json` 与固定目录，不声明平台存储；`db/` 只放 migration，由统一迁移器执行。
- 禁止模块私有关联表、实例目录、实例 manifest；实例不是实体。
- 模块经 `core/api/storage` 访问数据，不直连库、不跨表。
- 模块迁移放 `db/migrations/<NNN>_<name>.sql`，按模块注册顺序执行；已执行的迁移不得修改，只能追加。
- 模块的关联结果只写对象模型；模型见 `../core/internal/store/association.md`。
- 同一数据模型不得在模块内复制；需要新标准字段时先改存储契约与模型规则。
- 模块采集写入的资产必须归属明确项目：优先使用能力输入/配方映射中的 `project_id`，并同时写入 `asset.project_id` 与 `labels.project_id`；缺少项目归属的采集结果不得进入项目工作区。
- 迁移已完成；旧 `module/` 不再存在，新增模块一律落 `modules/`。
