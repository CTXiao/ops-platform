<!--
generated: core/internal/build/check/consistency.py --write
do not edit: 修改需求请改 NNN_*.md 后重跑 consistency.py --write
-->
# 需求清单

由需求卡生成，勿手工编辑。状态与执行项以卡为准。

| ID | 需求 | 状态 | owner | 优先级 | 批次 | 维度 | 标签 | 执行项 | 挂起 |
|---|---|---|---|---|---|---|---|---|---|
| 069 | [前端契约、规则与内容归位](069_frontendcontract.md) | done | lead | p0 | B49 | project, workspace | frontend,contract,rules,build | 6/6 | — |
| 070 | [控制台壳与对象地图](070_frontendshell.md) | accepted | lead | p0 | B49 | project, workspace | frontend,shell,console,ui | 0/7 | — |
| 071 | [交接采集与导出](071_handover.md) | accepted | lead | p1 | B49 | project, workspace | handover,collect,export,cli | 0/6 | — |
| 072 | [模块前端存量迁移](072_frontendmigrate.md) | accepted | lead | p1 | B49 | project, workspace | frontend,migrate,modules,docs | 0/7 | — |

## 维度

按主 target 分组；多 target 卡见主表。

| 维度 | 卡 |
|---|---|
| project | 069,070,071,072 |

## 分组

批次语义见 AGENTS.d/rules/workspace/requirement/batch.md 的「批次与分组」；本节由需求卡生成。

| 组 | 状态 | legacy | 卡 | 下一张可执行 | 挂起 |
|---|---|---|---|---|---|
| B49 | ready | 否 | 069,070,071,072 | 070 | — |

## 口径

- 状态：`accepted` 建卡即确认，`doing` 实施中，`done` 完成，`dropped` 废弃。
- `hold` 标记暂缓卡；挂起卡不计入「下一张可执行」，恢复时清 `hold`。
- 执行项写在 `## 标准需求卡` 的 `execution_items`；`batch<B06` 旧卡按卡内 `- [ ]` 行解析。
- 需求 `done` 要求全部执行项勾选。
