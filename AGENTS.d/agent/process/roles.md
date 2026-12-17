<!--
status: active
owner: lead
updated: 2026-12-18
confirmed_by: human
-->
# 角色与写范围

## 角色来源

- 角色 = 会话的 agent 名称/预设；本工作区只有 `lead`、`dev`、`review`、`release`。
- 会话不会因任务内容自动切换角色；一个会话同一时间只有一个角色。
- 未声明角色、或角色不在列表：只读，不得写（fail-closed）。
- 需要另一角色：新建对应预设的会话；或由 human 明确指派并声明“以 X 角色执行”。

## 任务 → 角色

| 任务形态 | 角色 |
|---|---|
| 改 `AGENTS.md`、规则、流程、路径登记、索引 | lead |
| 建/改 `project/` 代码、manifest、测试 | dev |
| 只读评审、出 blocker 报告 | review |
| 冻结、打 tag、写发布说明 | release |
| 裁决边界、删历史、强推 | human |

## 写范围

| 角色 | 主要写域 | 细则 |
|---|---|---|
| lead | `AGENTS.md`、`.agents/`、`AGENTS.d/agent/`、`AGENTS.d/project/platform/{requirement,design,spec}/`、`decision.md`、`archive/`、`outputs/output_agent/lead/` | `AGENTS.d/agent/lead/rules.md` |
| dev | `project/`、`AGENTS.d/project/platform/design/`、`AGENTS.d/project/platform/requirement/NNN_*.md` 的 `## 执行项`、`outputs/output_project/`、`outputs/output_agent/dev/` | `AGENTS.d/agent/dev/rules.md` |
| review | `outputs/output_agent/review/`；其余只读 | `AGENTS.d/agent/review/rules.md` |
| release | `AGENTS.d/project/platform/release_<topic>.md`、`outputs/output_agent/release/`；`project/` 只读 | `AGENTS.d/agent/release/rules.md` |

- 一个路径同一时间只允许一个写 owner。
- 设计文件的 owner 以文件头 `owner` 为准；同一文件同一时间只有一个写 owner。
- `requirement/NNN_*.md` 是唯一需求来源；`requirement/index.md` 由脚本生成，禁止手改。
- dev 只在自己名下需求的 `## 执行项` 勾选或改状态；需求状态与新增需求仅 lead 写。
- review 只读，只写评审报告；release 只做冻结/发布，不改代码。

## 角色细则

- 权限、交接、验证、禁止项：`AGENTS.d/agent/<role>/rules.md`。
- 任务执行入口：`process/execution.md`。
- 工作区放置：`process/workspace.md`。
