<!--
status: active
owner: lead
scope: workspace/project/packages
enforced_by: review
updated: 2026-12-22
-->
# 外部包

- 外部包与内置模块同模型、同校验；只依赖 `core/api`，不得导入 `core/internal`。
- 外部包不得声明 `cluster`、`server` 等已有命名空间的能力；使用自有命名空间。
- 外部包不携带 `core/` 改动，不要求底座升级。
