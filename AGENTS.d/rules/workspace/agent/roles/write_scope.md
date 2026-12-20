<!--
status: active
owner: lead
scope: workspace/agent/roles
enforced_by: review
updated: 2026-12-20
-->
# 写范围

| 帽子 | 主要写域 |
|---|---|
| lead | `AGENTS.md`、`.agents/`、`AGENTS.d/rules/`、`AGENTS.d/requirements/`、`outputs/output_agent/lead/` |
| dev | `project/`、`AGENTS.d/requirements/NNN_*.md` 的 `## 执行项`、`outputs/output_project/`、`outputs/output_agent/dev/` |
| review | `outputs/output_agent/review/`；其余只读 |
| release | `AGENTS.d/requirements/release_<topic>.md`、`outputs/output_agent/release/`；`project/` 只读 |

- 一个路径同一时间只允许一个写 owner。
- `requirements/NNN_*.md` 是唯一需求来源；`requirements/index.md` 由脚本生成，禁止手改。
- dev 只在自己名下需求的 `## 执行项` 勾选或改状态；需求状态与新增需求仅 lead 写。
- review 只读，只写评审报告；release 只做冻结/发布，不改代码。
- 新路径先登记 `../layout.md` 与本表，再创建；未登记路径不得写入。
- 发现子 agent 越权写入：立即停止该任务，保留 diff，重新派发。
