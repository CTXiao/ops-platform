<!--
status: active
owner: lead
scope: workspace/project/core/api
enforced_by: review
updated: 2026-12-22
-->
# 执行接口

- 创建 `POST /api/v1/executions`；查询 `GET /api/v1/executions/{id}`；事件 `GET /api/v1/executions/{id}/events`（SSE）。
- 事件字段按 `../internal/runtime/task.md`；不得裁剪 `status`、`message`、`at`、`progress`、`audit_id`。
- 创建接口必须返回执行对象，含 `id` 与状态；长执行提交即返回，不阻塞。
- SSE 断开时客户端降级为查询接口；查询与事件必须同一服务端状态。
- 接口实现不得绕过 runtime 直接推进执行状态。
