<!--
generated: core/internal/build/check/consistency.py --write
do not edit: 修改需求请改 NNN_*.md 后重跑 consistency.py --write
-->
# 需求清单

由需求卡生成，勿手工编辑。状态与执行项以卡为准。

| ID | 需求 | 状态 | owner | 优先级 | 批次 | 维度 | 标签 | 执行项 | 挂起 |
|---|---|---|---|---|---|---|---|---|---|
| 081 | [指挥台、项目工作区与平台能力三层职责](081_commandboundary.md) | accepted | lead | p0 | B53 | project, workspace | architecture,commandcenter,workspace,discovery,capabilities | 0/7 | — |

## 维度

按主 target 分组；多 target 卡见主表。

| 维度 | 卡 |
|---|---|
| project | 081 |

## 分组

批次语义见 AGENTS.d/rules/workspace/requirement/batch.md 的「批次与分组」；本节由需求卡生成。

| 组 | 状态 | legacy | 卡 | 下一张可执行 | 挂起 |
|---|---|---|---|---|---|
| B53 | ready | 否 | 081 | 081 | — |

## 口径

- 状态：`accepted` 建卡即确认，`doing` 实施中，`done` 完成，`dropped` 废弃。
- `hold` 标记暂缓卡；挂起卡不计入「下一张可执行」，恢复时清 `hold`。
- 执行项写在 `## 标准需求卡` 的 `execution_items`；`batch<B06` 旧卡按卡内 `- [ ]` 行解析。
- 需求 `done` 要求全部执行项勾选。
