<!--
status: active
owner: lead
updated: 2026-12-16
confirmed_by: human
-->
# 需求清单

需求唯一索引与状态来源。一条需求一行；正文在 `NNN_<topic>.md`，状态只在本表维护。

- 状态：`proposed` 待确认，`accepted` 已确认未开工，`doing` 实施中，`done` 已完成，`dropped` 废弃。
- 需求只能由 human 提出或由 human 确认的讨论结论产生；agent 不得自行新增 `accepted`。
- 每条 backlog 必须引用需求 ID；无需求的执行项不允许存在。
- 需求完成 = 其全部 backlog 条目完成且验收通过；完成后状态改 `done`，卡与 backlog 行保留。

## 清单

| ID | 需求 | 状态 | owner | 批次 | 验收摘要 | backlog |
|---|---|---|---|---|---|---|
| 001 | [平台目录与命名模型](001_platformmodel.md) | done | lead | B01 | 旧概念目录（infra/os/cloud/server）不存在；命名空间固定 5 个。 | — |
| 002 | [文档体系与唯一入口](002_docsstructure.md) | done | lead | B01 | 不存在第二入口或 README 索引。 | — |
| 003 | [模板生成与结构强校验](003_scaffold.md) | doing | lead | B02 | `scaffold.py` 可生成 module/dimension/workflow/doc/release。 | A002 |
| 004 | [需求体系与工作待办](004_requirement.md) | doing | lead | B02 | 每条 backlog 都引用需求 ID；无需求的条目不得存在。 | — |
| 005 | [服务器接维验收](005_serveracceptance.md) | accepted | dev | B03 | BMC 与 OS 各自有实体和 feature；验收 flow 可执行并出证据链。 | — |
| 006 | [凭据集中管理](006_credential.md) | accepted | lead | B03 | 同一概念只有一套表和一套轮换/审计；模块不建凭据目录。 | — |
| 007 | [执行引擎（任务 + workflow DAG）](007_execution.md) | accepted | dev | B04 | 同步/异步/失败重试共用同一模型；执行状态复用现有 task 表。 | D001 |
| 008 | [规则匹配器与无适配报错](008_rulematch.md) | accepted | dev | B04 | 强相关无匹配必须报错；弱相关空维度通过。 | D002 |
| 009 | [插件导入与注册](009_plugin.md) | proposed | dev | B04 | 内置与插件同一 manifest 模型都能加载。 | D003 |
| 010 | [认证与鉴权方式](010_auth.md) | proposed | human | B04 | 只有一处鉴权实现；未登录被拒；权限不足报错可审计。 | D004 |
| 011 | [离线部署脚本](011_deploy.md) | proposed | dev | B05 | 全新机器一次安装可启动；升级不丢 data 与 conf。 | D005 |
| 012 | [文档链接与旧路径检查](012_doclink.md) | accepted | lead | B02 | 故意写入旧路径能被拦下；`make check` 通过。 | A001 |

## 批次

| 批次 | 主题 | 来源 |
|---|---|---|
| B01 | 结构收敛：目录、命名、文档体系 | 2026-12-16 讨论 |
| B02 | 契约与工具：模板、schema、需求体系、文档检查 | 2026-12-16 讨论 |
| B03 | 领域验收：服务器接维、凭据模型 | 2026-12-16 讨论 |
| B04 | 运行时能力：执行、匹配、插件、认证 | 2026-12-15 讨论 |
| B05 | 交付：离线部署 | 2026-12-15 讨论 |
