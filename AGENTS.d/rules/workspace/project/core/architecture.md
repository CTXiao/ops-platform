<!--
status: active
owner: lead
scope: workspace/project/core
enforced_by: review
updated: 2026-12-20
-->
# core 架构

- 后端必须是 Go 单二进制，入口 `project/core/cmd/ops-platform`；禁止引入运行时外部依赖。
- 存储必须 SQLite WAL + `modernc.org/sqlite`；schema 必须在 `project/core/store/schema`。
- 前端必须 Vue3 + Vite，产物必须输出到 `project/core/shell/dist`，由同一二进制托管。
- 进度必须 SSE 为主、轮询降级；契约见 `api/task.md` 与 `runtime/task.md`。
- 认证必须反向代理鉴权；禁止内建账号体系与凭据存储；见 `api/auth.md`。
- module/flow 不是 Go 二进制的一部分，禁止套用本节。
- manifest 与 workflow 契约不属于 core：见 `../manifest.md`、`../flow/workflow.md`。
- 变更本基线必须按 `../../agent/change.md`。
