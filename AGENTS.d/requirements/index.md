<!--
generated: tooling/check/consistency.py --write
do not edit: 修改需求请改 NNN_*.md 后重跑 consistency.py --write
-->
# 需求清单

由需求卡生成，勿手工编辑。状态与执行项以卡为准。

| ID | 需求 | 状态 | owner | 优先级 | 批次 | 维度 | 标签 | 执行项 | 挂起 |
|---|---|---|---|---|---|---|---|---|---|
| 005 | [服务器接维验收](005_serveracceptance.md) | accepted | dev | p1 | B03 | project | domain, acceptance | 0/5 | 待范围重写与 lab 确认 |
| 007 | [执行引擎（任务 + workflow DAG）](007_execution.md) | accepted | dev | p0 | B04 | project | runtime | 0/1 | 暂缓，等交付清理完成 |
| 008 | [规则匹配器与无适配报错](008_rulematch.md) | accepted | dev | p1 | B04 | project | runtime, registry | 0/1 | 待排期 |
| 013 | [V4 硬规矩落地](013_v4compliance.md) | accepted | lead | p2 | B03 | project | compliance, v4 | 4/10 | 暂缓，等交付清理完成 |

## 维度

按主 target 分组；多 target 卡见主表。

| 维度 | 卡 |
|---|---|
| project | 005,007,008,013 |

## 分组

批次语义见 AGENTS.d/rules/workspace/requirement/batch.md 的「批次与分组」；本节由需求卡生成。

| 组 | 状态 | legacy | 卡 | 下一张可执行 | 挂起 |
|---|---|---|---|---|---|
| B03 | ready | 是 | 005,013 | — | 005,013 |
| B04 | ready | 是 | 007,008 | — | 007,008 |

## 口径

- 状态：`proposed` 待确认，`accepted` 已确认，`doing` 实施中，`done` 完成，`dropped` 废弃。
- `hold` 标记暂缓卡；挂起卡不计入「下一张可执行」，恢复时清 `hold`。
- 执行项写在卡内 `## 执行项`，格式 `- [ ] 标题 | owner=… | 状态=open|doing|blocked | 验收=…`。
- 需求 `done` 要求全部执行项勾选。
