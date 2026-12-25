<!--
status: active
owner: lead
scope: workspace/project/core/internal/runtime
enforced_by: review
updated: 2026-12-25
-->
# 执行与进度模型

- 执行必须分四层：`Execution`（执行实例）→ `Stage`（阶段/模块）→ `Task`（任务）→ `Action`（动作）；Action 下可选命令级子动作，按 Action 递归。
- 状态只能是 `pending|running|success|failed|timeout|skipped|retrying|partial|waiting_confirmation|cancelled`；卡住用 `stuck` 标记，不新增状态。
- 每层必须记录：`id`、`parent_id`、`node_type`、`name`、`status`、起止时间、`progress`、输出摘要/引用、错误码/信息、`retry_count`、`target_object`、`operator`、`audit_id`、心跳、`stuck`。
- 任何执行必须挂 `ExecutionContext`；禁止静默执行。
- 作用于业务对象的执行必须带 `project_id` 并持久化在 Execution；服务端入口与内部子执行都从请求项目上下文传递，不允许悬空业务执行。
- 每次编排运行必须创建带 `project_id` 的根 Execution，root 记录整体成功/失败；capability 子执行记录步骤，core-only 步骤也由根执行覆盖。动作适用性校验失败时不得创建根执行。
- 事件必须带 `execution_id`、`stage_id`、`task_id`、`action_id`、`node_type`、`status`、`progress`、`message`、`retry_count`、`audit_id`、`at`；传输见 `../../api/task.md`。
- 进度事件必须到 Action 级；事件必须与 `audit_log` 关联。
- 人工确认、暂停、继续、取消必须作为状态或事件记录，`waiting_confirmation` 必须可审计。
- 采集必须按 `raw` → `filter` → `refine` → `match` → `associate` 推进；每步输出必须落任务目录或 SQLite 索引；workflow/规则文件路径必须写进步骤审计。
