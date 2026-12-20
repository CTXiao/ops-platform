<!--
status: active
owner: lead
scope: workspace/project/module
enforced_by: review
updated: 2026-12-20
-->
# 模块存储边界

- 模块只声明 feature 与维度，不声明存储。
- 禁止模块私有关联表、实例目录、实例 manifest；实例不是实体。
- 模块的 associate 结果只写 `asset`；模型见 `../core/store/association.md`。
- 同一数据模型不得在模块内复制；需要新标准字段时改 store schema 与模型规则。
