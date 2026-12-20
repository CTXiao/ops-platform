<!--
status: active
owner: lead
scope: workspace/project/core/shell
enforced_by: review
updated: 2026-12-20
-->
# 任务进度界面

- 前端必须展示总进度、模块进度、任务列表、步骤详情、卡住/超时/失败原因；禁止只给总百分比。
- 进度来自 SSE，断开时降级轮询；不得用本地估算替代服务端状态。
- 失败必须展示可读原因与对应 step，不只显示错误码。
