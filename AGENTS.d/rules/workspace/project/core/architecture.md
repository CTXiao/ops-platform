<!--
status: active
owner: lead
scope: workspace/project/core
enforced_by: review
updated: 2026-12-22
-->
# core 架构

- `core/` 是平台底座，入口 `core/main.go`；`core/` 不是模块，不写 `module.json`。
- `core/api/` 是唯一公开契约；`modules/`、`orchestrations/`、`packages/` 只能依赖 `core/api/`。
- `core/internal/` 是平台实现，由 Go `internal` 强制外部不可导入。
- `core/frontend/` 是统一页面容器；模块 `frontend/` 只提供片段，不建独立 SPA。
- 后端 Go 单二进制，全量编译 + 运行时按需启动；未启用模块不注册、不暴露 API、前端入口隐藏。
- 前端 Vue3 + Vite，产物由 `core/frontend/` 容器统一打包并由同一二进制托管。
- 存储统一 SQLite 或本地文件 + 统一存储接口；模块不直连库、不跨表。
- 执行进度必须到动作级，事件同时关联审计。
- `core/` 不写厂商命令、场景 workflow、业务页面。
