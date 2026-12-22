<!--
status: active
owner: lead
scope: workspace/project/core/internal/runtime
enforced_by: review
updated: 2026-12-22
-->
# 执行与进度模型

- 执行必须分四层：`Execution`（执行实例）→ `Stage`（阶段/模块）→ `Task`（任务）→ `Action`（动作）；Action 下可选命令级子动作，按 Action 递归。
- 状态只能是 `pending|running|success|failed|timeout|skipped|retrying|partial|waiting_confirmation|cancelled`；卡住用 `stuck` 标记，不新增状态。
- 每层必须记录：`id`、`parent_id`、`node_type`、`name`、`status`、起止时间、`progress`、输出摘要/引用、错误码/信息、`retry_count`、`target_object`、`operator`、`audit_id`、心跳、`stuck`。
- 任何执行必须挂 `ExecutionContext`；禁止静默执行。
- 事件必须带 `execution_id`、`stage_id`、`task_id`、`action_id`、`node_type`、`status`、`progress`、`message`、`retry_count`、`audit_id`、`at`；传输见 `../../api/task.md`。
- 进度事件必须到 Action 级；事件必须与 `audit_log` 关联。
- 人工确认、暂停、继续、取消必须作为状态或事件记录，`waiting_confirmation` 必须可审计。
- 采集必须按 `raw` → `filter` → `refine` → `match` → `associate` 推进；每步输出必须落任务目录或 SQLite 索引；workflow/规则文件路径必须写进步骤审计。
