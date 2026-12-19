<!--
generated: tooling/check/consistency.py --write
do not edit: 修改需求请改 NNN_*.md 后重跑 consistency.py --write
-->
# 需求清单

由需求卡生成，勿手工编辑。状态与执行项以卡为准。

| ID | 需求 | 状态 | owner | 优先级 | 批次 | 维度 | 标签 | 执行项 | 挂起 |
|---|---|---|---|---|---|---|---|---|---|
| 000 | [平台基线选型](000_platformbaseline.md) | done | lead | p1 | B00 | project | baseline, platform | — | — |
| 001 | [平台目录与命名模型](001_platformmodel.md) | done | lead | p1 | B01 | project | structure, naming | — | — |
| 002 | [文档体系与唯一入口](002_docsstructure.md) | done | lead | p1 | B01 | workspace | docs | — | — |
| 003 | [模板生成与结构强校验](003_scaffold.md) | done | lead | p1 | B02 | project | tooling | — | — |
| 004 | [需求体系与执行项](004_requirement.md) | done | lead | p0 | B02 | workspace | process | — | — |
| 005 | [服务器接维验收](005_serveracceptance.md) | accepted | dev | p1 | B03 | project | domain, acceptance | 0/5 | D0015 |
| 006 | [凭据集中管理](006_credential.md) | dropped | lead | p2 | B03 | project | security | — | — |
| 007 | [执行引擎（任务 + workflow DAG）](007_execution.md) | accepted | dev | p0 | B04 | project | runtime | 0/1 | D0015 |
| 008 | [规则匹配器与无适配报错](008_rulematch.md) | accepted | dev | p1 | B04 | project | runtime, registry | 0/1 | D0015 |
| 009 | [插件导入与注册](009_plugin.md) | dropped | dev | p2 | B04 | project | plugin | — | — |
| 010 | [认证与鉴权方式](010_auth.md) | done | human | p0 | B04 | project | security, api | 1/1 | — |
| 011 | [部署脚本（systemd）](011_deploy.md) | dropped | dev | p2 | B05 | workspace | deploy | — | — |
| 012 | [文档链接与旧路径检查](012_doclink.md) | done | lead | p1 | B02 | workspace | docs, tooling | 1/1 | — |
| 013 | [V4 硬规矩落地](013_v4compliance.md) | accepted | lead | p2 | B03 | project | compliance, v4 | 4/10 | D0015 |
| 014 | [文档与决策治理整改](014_governancecleanup.md) | done | lead | p1 | B03 | workspace | docs, structure, governance | 9/9 | — |
| 015 | [规范归位与执行边界](015_specplacement.md) | done | lead | p1 | B03 | workspace, agent | docs, structure, execution | 6/6 | — |
| 016 | [AGENTS.md 入口化](016_agentscompact.md) | done | lead | p1 | B03 | workspace | docs, structure | 4/4 | — |
| 017 | [状态聚合脚本与 ops-status 绑定](017_statusagg.md) | done | dev | p1 | B06 | project | tooling, status | 5/5 | — |
| 018 | [需求卡字段可机读增强](018_cardformat.md) | done | lead | p1 | B06 | workspace | process, format | 3/3 | — |
| 019 | [校验与门禁快档增强](019_gatecheck.md) | done | dev | p1 | B06 | project | tooling, gate | 5/5 | — |
| 020 | [ops 命令前置检查](020_preflight.md) | done | dev | p2 | B06 | project, agent | tooling, command | 4/4 | — |
| 021 | [需求分组交付（batch 语义与批次计划）](021_groupdelivery.md) | done | dev | p1 | B06 | workspace | process, group | 4/4 | — |
| 022 | [移除 extension 示例](022_removeextension.md) | done | dev | p2 | B07 | project | cleanup,extension | 2/2 | — |
| 023 | [角色帽子化与角色细则合并](023_rolehat.md) | done | lead | p1 | B08 | agent, workspace | process, roles | 4/4 | — |
| 024 | [跨维度需求入口（Phase 1）](024_requirementslayer.md) | done | lead | p1 | B09 | workspace, project, agent | process, requirements | 4/4 | — |
| 025 | [决策层跨维度（Phase 2）](025_decisionlayer.md) | done | lead | p1 | B10 | workspace, project, agent | process, decisions | 4/4 | — |
| 026 | [方法层独立（Phase 3）](026_methodslayer.md) | done | lead | p1 | B11 | workspace, agent, project | process, methods | 3/3 | — |
| 027 | [真相层分层（Phase 4）](027_truthlayer.md) | done | lead | p1 | B12 | agent, workspace | process, truth | 3/3 | — |
| 028 | [三维统一与方法/归档下沉（Phase 5）](028_dimensions.md) | done | lead | p1 | B13 | agent, project, workspace | process, dimensions | 4/4 | — |
| 029 | [去掉 platform 子目录](029_liftplatform.md) | done | lead | p1 | B14 | project, workspace | project, structure | 4/4 | — |
| 030 | [规则/方法/设计/规范分工](030_rulesmethods.md) | done | lead | p1 | B15 | agent, project, workspace | process, structure | 3/3 | — |
| 031 | [方法归 agent 工作流](031_methodowner.md) | done | lead | p1 | B16 | agent, project, workspace | process, structure | 3/3 | — |
| 032 | [文档一致性修正（第一批）](032_docconsistency.md) | done | lead | p1 | B17 | agent, workspace, project | docs, consistency, cleanup | 9/9 | — |
| 033 | [暂缓状态模型与决策账本修正](033_holdstate.md) | done | lead | p1 | B18 | project, agent, workspace | governance, status, tooling | 9/9 | — |
| 034 | [卫生清理与规则去重](034_hygiene.md) | done | lead | p1 | B19 | agent, workspace, project | cleanup, docs, structure | 6/6 | — |
| 035 | [命令面与红线收敛](035_commandsurface.md) | done | lead | p2 | B20 | agent, workspace, project | docs, commands, roles | 5/5 | — |
| 036 | [skill 与规则同步](036_skillsync.md) | done | lead | p1 | B21 | agent, project | skills, docs, tooling | 6/6 | — |
| 037 | [skill 引用改为全路径](037_skillpaths.md) | done | lead | p2 | B22 | agent | skills, docs | 3/3 | — |
| 038 | [删除 ops-check 与 ops-refresh](038_skillslim.md) | done | lead | p2 | B23 | agent | skills, commands, cleanup | 3/3 | — |
| 039 | [skill 审计与瘦身](039_skillaudit.md) | done | lead | p2 | B24 | agent | skills, docs, cleanup | 5/5 | — |
| 040 | [删除 ops-deliver 并入 ops-status](040_deliverfold.md) | done | lead | p2 | B25 | agent | skills, commands, cleanup | 4/4 | — |

## 维度

按主 target 分组；多 target 卡见主表。

| 维度 | 卡 |
|---|---|
| agent | 023,027,028,030,031,032,034,035,036,037,038,039,040 |
| project | 000,001,003,005,006,007,008,009,010,013,017,019,020,022,029,033 |
| workspace | 002,004,011,012,014,015,016,018,021,024,025,026 |

## 分组

批次语义见 AGENTS.d/requirements/method.md 的「分组」；本节由需求卡生成。

| 组 | 状态 | legacy | 卡 | 下一张可执行 | 挂起 |
|---|---|---|---|---|---|
| B00 | landed | 是 | 000 | — | — |
| B01 | landed | 是 | 001,002 | — | — |
| B02 | landed | 是 | 003,004,012 | — | — |
| B03 | ready | 是 | 005,006,013,014,015,016 | — | 005,013 |
| B04 | ready | 是 | 007,008,009,010 | — | 007,008 |
| B05 | landed | 是 | 011 | — | — |
| B06 | landed | 否 | 017,018,019,020,021 | — | — |
| B07 | landed | 否 | 022 | — | — |
| B08 | landed | 否 | 023 | — | — |
| B09 | landed | 否 | 024 | — | — |
| B10 | landed | 否 | 025 | — | — |
| B11 | landed | 否 | 026 | — | — |
| B12 | landed | 否 | 027 | — | — |
| B13 | landed | 否 | 028 | — | — |
| B14 | landed | 否 | 029 | — | — |
| B15 | landed | 否 | 030 | — | — |
| B16 | landed | 否 | 031 | — | — |
| B17 | landed | 否 | 032 | — | — |
| B18 | landed | 否 | 033 | — | — |
| B19 | landed | 否 | 034 | — | — |
| B20 | landed | 否 | 035 | — | — |
| B21 | landed | 否 | 036 | — | — |
| B22 | landed | 否 | 037 | — | — |
| B23 | landed | 否 | 038 | — | — |
| B24 | landed | 否 | 039 | — | — |
| B25 | landed | 否 | 040 | — | — |

## 口径

- 状态：`proposed` 待确认，`accepted` 已确认，`doing` 实施中，`done` 完成，`dropped` 废弃。
- `hold` 标记暂缓卡；挂起卡不计入「下一张可执行」，恢复时清 `hold`。
- 执行项写在卡内 `## 执行项`，格式 `- [ ] 标题 | owner=… | 状态=open|doing|blocked | 验收=…`。
- 需求 `done` 要求全部执行项勾选。
