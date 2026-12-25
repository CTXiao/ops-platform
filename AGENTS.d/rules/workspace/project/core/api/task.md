<!--
status: active
owner: lead
scope: workspace/project/core/api
enforced_by: review
updated: 2026-12-25
confirmed_by: human
-->
# 执行接口

- 创建 `POST /api/v1/executions`；查询 `GET /api/v1/executions/{id}`；事件 `GET /api/v1/executions/{id}/events`（SSE）。
- 取消 `POST /api/v1/executions/{id}/cancel?project_id=<id>`：只允许取消当前项目的执行；运行中动作收到 context 取消，根执行与未完成动作进入 `cancelled`。
- 能力超时由 runtime 使用 `context.WithTimeout` 包裹 handler，超时动作与执行聚合为 `timeout`，不得无限保持 `running`。
- 事件字段按 `../internal/runtime/task.md`；不得裁剪 `status`、`message`、`at`、`progress`、`audit_id`。
- 创建接口必须返回执行对象，含 `id` 与状态；长执行提交即返回，不阻塞。
- 编排运行提交返回一个根执行；根执行按计划展开为唯一 ID 的阶段、任务、动作，独立步骤与目标可并行，同一目标写操作互斥。
- 多个编排运行可以同时存在；单任务失败只标记相关节点，聚合状态必须区分 `success`、`partial`、`failed`、`cancelled`，不得以首错覆盖其他独立任务。
- SSE 断开时客户端降级为查询接口；查询与事件必须同一服务端状态。
- 接口实现不得绕过 runtime 直接推进执行状态。
