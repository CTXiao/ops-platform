<!--
status: active
owner: lead
scope: workspace/project/core/runtime
enforced_by: review
updated: 2026-12-20
-->
# 任务模型

- 执行必须分三层：`Task`（全局）、`Node`（模块）、`Step`（对象/检查项/命令）；`Step` 必须可展开日志。
- `Task`/`Node`/`Step` 状态只能是 `pending|running|success|failed|timeout|blocked|skipped|cancelled`。
- 每层必须记录：起止时间与耗时、当前步骤描述、输出摘要或错误、中间产物引用、心跳时间、超时阈值、卡住标记。
- 任何执行必须挂 `TaskContext`；禁止静默执行。
- 事件必须带 `task_id`、`node_id`、`step_id`、`status`、`message`、`at`；传输见 `../api/task.md`。
- 采集必须按 `raw` → `filter` → `refine` → `match` → `associate` 推进；每步输出必须落任务目录或 SQLite 索引；workflow/规则文件路径必须写进步骤审计。
