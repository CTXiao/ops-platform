<!--
status: active
owner: lead
scope: workspace/project/core
enforced_by: review
updated: 2026-12-20
-->
# core 架构基线

- 后端：Go 单二进制，入口 `project/core/cmd/ops-platform`；不引入运行时外部依赖。
- 存储：SQLite WAL + `modernc.org/sqlite`；schema 在 `project/core/store/schema`。
- 前端：Vue3 + Vite，产物在 `project/core/shell/dist`；由同一二进制托管。
- 进度：SSE 为主、轮询降级；契约见 `api/task.md` 与 `runtime/task.md`。
- 认证：默认反向代理鉴权；不内建账号体系与凭据存储；见 `api/auth.md`。
- 交付形态：`project/` 即项目根；发布只复制 `project/`；目录与命名见 `../layout.md`、`../naming.md`。
- manifest 与 workflow 契约不属于 core：见 `../manifest.md`、`../flow/workflow.md`。

变更本基线按 `../../agent/change.md`；module/flow 不是 Go 二进制的一部分，不适用本节。
