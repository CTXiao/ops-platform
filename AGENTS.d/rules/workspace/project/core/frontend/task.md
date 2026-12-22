<!--
status: active
owner: lead
scope: workspace/project/core/frontend
enforced_by: review
updated: 2026-12-22
-->
# 执行进度界面

- 前端必须按 Execution → Stage → Task → Action 四层展示总进度、阶段进度、任务进度、动作详情。
- 必须展示状态、耗时、重试次数、卡住标记、输出摘要、错误码与可读错误信息；禁止只给总百分比。
- 进度来自 SSE，断开时降级轮询；不得用本地估算替代服务端状态。
- 失败必须展示对应 stage/task/action 与可读原因，不只显示错误码。
- `waiting_confirmation`、`partial`、`retrying`、`cancelled` 必须有独立可见样式与文案。
