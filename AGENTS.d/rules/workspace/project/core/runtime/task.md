<!--
status: active
owner: lead
scope: workspace/project/core/runtime
enforced_by: review
updated: 2026-12-20
-->
# 任务模型

| 层 | 含义 |
|---|---|
| `Task` | 一次全局执行，例如一次深度巡检 |
| `Node` | 模块级任务，例如网络设备、OS、K8s、BMC |
| `Step` | 对象/检查项/命令级执行；必须可展开日志 |

## 状态

`pending | running | success | failed | timeout | blocked | skipped | cancelled`

- 每层至少记录：起止时间与耗时、当前步骤描述、输出摘要或错误、中间产物引用、心跳时间、超时阈值、卡住标记。
- 任何执行必须挂 `TaskContext`；禁止静默执行。
- 事件必须带 `task_id`、`node_id`、`step_id`、`status`、`message`、`at`；传输见 `../api/task.md`。

## 采集流水线

`raw` → `filter` → `refine` → `match` → `associate`；每步输出必须落任务目录或 SQLite 索引；workflow/规则文件路径写进步骤审计记录。
