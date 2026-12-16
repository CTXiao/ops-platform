<!--
status: active
owner: lead
updated: 2026-12-16
source: AGENTS.d/archive/v4_landing_plan.md
confirmed_by: human
-->
# 平台状态与缺口

只记录需求到实现的映射与事实缺口；不写计划、不写待办。计划与待办见 `backlog.md`，已决策见 `../decision/landing.md`。

状态：`done` 已落地，`partial` 部分落地，`pending` 未落地。

## 1. 架构与模型

| 要求 | 状态 | 落地位置 | 事实缺口 | backlog |
|---|---|---|---|---|
| 唯一树状真相源 | done | `project/platform/00_manifest.json`；5 个命名空间；69 个 `00_manifest` | 新增实体必须过校验器 | — |
| 概念不建目录 | done | `AGENTS.md` §2.3；无资源实例概念目录 | 虚拟视图未实现 | — |
| 插件与内置统一模型 | partial | `module/` 与 `extension/example` 同 manifest 模型 | 无导入与注册加载器（需求未定） | — |
| 树节点 + 资源实例 | partial | `entity` 字段；SQLite `asset` 表 | 无实例注册与标准字段 API | — |
| 对象按 module/feature 组织 | done | `module/<context>/<entity>` + `features[]` + `dimensions` | `os` 上下文无实体 | — |
| 一级 module 按 context 划分 | done | `server/network/os/service/cluster/cloud` | — | — |
| 服务器接维验收 | partial | `module/server/bmc`；`domain/server_acceptance.md` | 无 OS 实体、无验收 flow、无检查/巡检 feature | — |

## 2. 执行与反馈

| 要求 | 状态 | 落地位置 | 事实缺口 | backlog |
|---|---|---|---|---|
| 一切执行任务化 | partial | `core/runtime`；`/api/v1/tasks` | 无真实执行器，任务只创建不推进 | D001 |
| 任务/步骤持久化 | done | `core/store/sqlite.go` | schema 单文件，无版本化 migration | — |
| 模块/任务/步骤三级进度 | partial | 任务模型、SSE、`TaskProgress.vue` | 无模块级编排 | D001 |
| 状态八态/心跳/卡住 | partial | `runtime.Status`；SQLite `heartbeat_at/stuck` | 无心跳写入与卡住扫描 | D001 |
| 七种执行模式 | partial | `features[].mode` 枚举 | 仅 sync/async 有骨架 | D001 |
| 事事有反馈 | partial | SSE + 事件结构 | 执行链路未接入 TaskContext | D001 |

## 3. 版本适配与规则

| 要求 | 状态 | 落地位置 | 事实缺口 | backlog |
|---|---|---|---|---|
| 强/弱相关规则化 | partial | `entity` + `applicability`（部分模块） | 无规则匹配器；部分模块无 `applicability` | D002 |
| 无适配明确报错 | pending | 无 | 无错误码与匹配失败提示 | D002 |
| 规则/过滤可审计 | partial | `rules/` 目录；任务 artifact 表 | 无运行时规则命中记录 | — |

## 4. Workflow 与可视化

| 要求 | 状态 | 落地位置 | 事实缺口 | backlog |
|---|---|---|---|---|
| 顶层 workflow 定义 | done | `flow/<context>/<entity>/workflow.yaml` + manifest | — | — |
| DAG 校验/高危确认 | done | `tooling/validator` | — | — |
| Workflow 执行器 | pending | 无 | 无 DAG runner、子查询、并发、重试 | D001 |
| DAG 可视化 | pending | 前端仅任务进度 | 无 WorkflowGraph 组件与 API | — |

## 5. AI 与安全

| 要求 | 状态 | 落地位置 | 事实缺口 | backlog |
|---|---|---|---|---|
| 强 Schema/元数据 | partial | `00_manifest` + JSON Schema + validator | schema 与运行时对象未绑定 | — |
| Tool 化能力描述 | partial | `features[]`；`core/ai` | 未生成 Tool 描述 | — |
| 外部模型只读、人工确认 | partial | `core/ai` 只读接口 | 无 Bridge、脱敏白名单、审计 | — |
| 禁止外部模型执行 | done | `spec/ai.md` + 只读接口 | 运行时鉴权未实现 | D004 |
| 凭据集中管理 | pending | 仅 `secrets` 引用约定 | 无 `core/security` 与 credential 表 | — |

## 6. 技术选型与部署

| 要求 | 状态 | 落地位置 | 事实缺口 | backlog |
|---|---|---|---|---|
| Go 单二进制 | done | `core`；`go test`/`go build` 通过 | 前端未 embed 进二进制 | — |
| SQLite WAL | done | `core/store/schema/001_init.sql`；`core/store/sqlite.go` | 无版本化 migration | — |
| Vue3 静态资源 | done | `core/shell`；`npm run build` 通过 | — | — |
| 插件目录/zip | partial | `extension/example` | 无导入器与签名校验（需求未定） | — |
| 离线单目录部署 | pending | `Makefile`、`conf/config.example.yaml` | 无 systemd 与一键部署脚本（落地时再定） | — |

## 7. 开发、测试、发布流程

| 要求 | 状态 | 落地位置 | 事实缺口 | backlog |
|---|---|---|---|---|
| 开发/评审/发布规则 | done | `AGENTS.d/agent/**` | — | — |
| 新需求/变更/诊断流程 | done | `AGENTS.d/agent/process/**` | — | — |
| 校验器与一键门禁 | done | `tooling/validator`、`tooling/check` | 未接 Gitee CI 流水线 | — |
| 单元测试 | partial | Go manifest/store/runtime；Python validator | 无业务模块测试 | — |
| 集成/E2E 测试 | pending | 无 | 无端到端用例 | — |
| 正式 release/tag | pending | `AGENTS.d/agent/release/rules.md` | 未产生 tag 与发布说明 | — |
| 文档链接与旧路径检查 | pending | 无 | 无自动检查脚本 | A001 |
| 需求登记与追踪 | done | `requirement/index.md`、`status/backlog.md` | 无自动编号与跨表校验 | R004 |

## 8. 维护规则

- 只写事实状态；计划与待办写 `backlog.md` 并用 ID 引用。
- 每项 `partial/pending` 必须有 `backlog` ID 或显式 `—`。
- 需求变化先改本表，再改实现；不改 `../archive/v4_landing_plan.md`。
- 过期项标 `archived` 并写替代；不静默删除。
