<!--
generated: core/internal/build/check/consistency.py --write
do not edit: 修改需求请改 NNN_*.md 后重跑 consistency.py --write
-->
# 需求清单

由需求卡生成，勿手工编辑。状态与执行项以卡为准。

| ID | 需求 | 状态 | owner | 优先级 | 批次 | 维度 | 标签 | 执行项 | 挂起 |
|---|---|---|---|---|---|---|---|---|---|
| 069 | [前端契约、规则与内容归位](069_frontendcontract.md) | done | lead | p0 | B49 | project, workspace | frontend,contract,rules,build | 6/6 | — |
| 070 | [控制台壳与对象地图](070_frontendshell.md) | done | lead | p0 | B49 | project, workspace | frontend,shell,console,ui | 7/7 | — |
| 071 | [交接采集与导出](071_handover.md) | done | lead | p1 | B49 | project, workspace | handover,collect,export,cli | 6/6 | — |
| 072 | [模块前端存量迁移](072_frontendmigrate.md) | done | lead | p1 | B49 | project, workspace | frontend,migrate,modules,docs | 7/7 | — |
| 073 | [功能清单与编排契约](073_functionmanifest.md) | done | lead | p0 | B50 | project, workspace | function,manifest,contract,build | 5/5 | — |
| 074 | [浅色五色与区域解锁](074_consolelight.md) | done | lead | p0 | B50 | project, workspace | frontend,theme,gating,perspective | 5/5 | — |
| 075 | [功能目录与编排画布](075_functioncatalog.md) | done | lead | p0 | B50 | project, workspace | frontend,catalog,orchestration | 5/5 | — |
| 076 | [数据落地功能](076_landingfunctions.md) | done | lead | p0 | B50 | project, workspace | function,landing,baseline,collection | 6/6 | — |
| 077 | [注册表补全功能与编排](077_registryfunctions.md) | done | lead | p1 | B51 | project, workspace | frontend,registry,functions,orchestration | 4/4 | — |
| 078 | [对象台账与地图工作区](078_objectmapux.md) | done | lead | p0 | B52 | project, workspace | frontend,objects,map,object-types,taxonomy | 4/4 | — |
| 079 | [功能与编排声明分类及高密度布局](079_functiontaxonomyux.md) | done | lead | p0 | B52 | project, workspace | frontend,functions,orchestration,taxonomy,layout | 5/5 | — |
| 080 | [独立指挥台与项目工作区导航](080_overviewux.md) | done | lead | p0 | B52 | project, workspace | frontend,overview,commandcenter,navigation | 4/4 | — |
| 081 | [指挥台、项目工作区与平台能力三层职责](081_commandboundary.md) | accepted | lead | p0 | B53 | project, workspace | architecture,commandcenter,workspace,discovery,capabilities | 0/7 | — |

## 维度

按主 target 分组；多 target 卡见主表。

| 维度 | 卡 |
|---|---|
| project | 069,070,071,072,073,074,075,076,077,078,079,080,081 |

## 分组

批次语义见 AGENTS.d/rules/workspace/requirement/batch.md 的「批次与分组」；本节由需求卡生成。

| 组 | 状态 | legacy | 卡 | 下一张可执行 | 挂起 |
|---|---|---|---|---|---|
| B49 | landed | 否 | 069,070,071,072 | — | — |
| B50 | landed | 否 | 073,074,075,076 | — | — |
| B51 | landed | 否 | 077 | — | — |
| B52 | landed | 否 | 078,079,080 | — | — |
| B53 | ready | 否 | 081 | 081 | — |

## 口径

- 状态：`accepted` 建卡即确认，`doing` 实施中，`done` 完成，`dropped` 废弃。
- `hold` 标记暂缓卡；挂起卡不计入「下一张可执行」，恢复时清 `hold`。
- 执行项写在 `## 标准需求卡` 的 `execution_items`；`batch<B06` 旧卡按卡内 `- [ ]` 行解析。
- 需求 `done` 要求全部执行项勾选。
