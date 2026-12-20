<!--
status: active
owner: lead
scope: workspace/project/core/api
enforced_by: review
updated: 2026-12-20
-->
# 任务接口

- 主通道 SSE `/api/v1/tasks/{id}/events`；降级轮询 `GET /api/v1/tasks/{id}`。
- 事件字段按 `../runtime/task.md`；不得裁剪 `status`、`message`、`at`。
- 任务创建/查询接口必须返回 `task_id` 与状态；长任务提交即返回，不阻塞。
- 接口实现不得绕过 runtime 直接推进 Task 状态。
