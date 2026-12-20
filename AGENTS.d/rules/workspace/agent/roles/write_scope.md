<!--
status: active
owner: lead
scope: workspace/agent/roles
enforced_by: review
updated: 2026-12-20
-->
# 写范围

- 一个路径同一时间只允许一个写 owner；跨帽任务顺序执行。
- 各帽写域必须在各自 `access.md` 声明：`lead/access.md`、`dev/access.md`、`review/access.md`、`release/access.md`。
- 新路径必须先登记 `../layout.md`（规则树/工作区）或 `../../../project/layout.md`（工程目录），再创建；未登记路径不得写入。
- `requirements/NNN_*.md` 是唯一需求来源；`requirements/index.md` 由脚本生成，禁止手改。
- 发现子 agent 越权写入：立即停止该任务，保留 diff，重新派发。
