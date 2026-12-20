<!--
status: active
owner: lead
scope: workspace/agent/roles
enforced_by: review
updated: 2026-12-20
-->
# 帽子模型

- 角色 = 执行帽（hat），不是会话身份；本工作区只有 `lead`、`dev`、`review`、`release`。
- 默认帽来自会话预设；执行会话按任务步骤声明并切换，不需要 human 指派。
- 一个任务可以顺序戴多顶帽；每一步只允许一个帽。
- 未声明或未知帽：只读，不得写（fail-closed）。
- 写前声明 `hat: <name>`；声明后才写；声明与写入同一次会话。
- human 只给目标、边界和期望结果，可否决帽；不负责选帽/切帽。

## 任务 → 帽

| 任务形态 | 帽子 |
|---|---|
| 改 `AGENTS.md`、规则、流程、路径登记、索引 | lead |
| 建/改 `project/` 代码、manifest、测试、工具链 | dev |
| 只读评审、出 blocker 报告 | review |
| 冻结、打 tag、写发布说明 | release |
| 裁决边界、删历史、强推 | human |

- 跨帽任务顺序执行，不并行写同一路径。
- 实现帽与评审帽不能同一个 pass 自批。
