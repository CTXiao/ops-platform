# 外部包样例

- 与内置模块同模型：`module.json` + `backend/` + `docs/`。
- 放到 `project/packages/<name>/` 并由 builder 扫描后即成为外部导入包。
- 只依赖 `core/api`，不得导入 `core/internal`。
- 本目录只是文档样例，不参与默认构建。
