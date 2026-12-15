<!--
status: active
owner: lead
updated: 2026-12-16
source: docs/platform/v4_landing_plan.md
confirmed_by: human
-->
# V4 合规矩阵与缺口

本文件只记录 V4 要求到实现/规则的映射，不重复 V4 背景。状态：`done` 已落地、`partial` 部分、`pending` 未落地。

## 1. 架构与模型

| V4 要求 | 状态 | 落地位置 | 缺口/下一步 |
|---|---|---|---|
| 唯一树状真相源 | done | `project/platform/00_manifest.json`；`core-* / mod_* / flow-* / ext-*`；67 个 `00_manifest` | 新增实体必须过校验器 |
| 目录=实体，概念不建目录 | done | `AGENTS.md` §1.1；无 `infra/os/cloud/server` 目录 | 概念用 `entity.domain/type/tags` + 虚拟视图 |
| 插件=内置场景统一 | partial | `mod_*` 与 `ext-example` 同 manifest 模型 | 缺 zip 导入/注册加载器 |
| 树节点+资源实例简化 | partial | `entity` 字段、SQLite `asset` 表 | 资源实例注册/标准字段 API 未实现 |
| 业务对象按 module/feature 组织 | done | `mod_<context>_<subject>` + `features[]` + `dimensions` | `os` 模块待真实 feature 后再建 |
| 一级 module 按 context 划分 | done | `server/network/os/service/cluster/cloud`；空壳模块已删 | 新增模块须有 responsibilities + feature/子模块 |
| 服务器接维验收 | partial | `mod_server_bmc`；`08_server_acceptance.md` | 待建 `mod_os_linux`、`flow_server_acceptance` 与检查/巡检 feature |

## 2. 执行与反馈

| V4 要求 | 状态 | 落地位置 | 缺口/下一步 |
|---|---|---|---|
| 一切执行任务化 | partial | `core-backend/internal/task`；`/api/v1/tasks` | 任务 API 已通；真实执行器未实现 |
| 任务/步骤持久化 | done | `internal/store/sqlite.go`；`/api/v1/tasks` | 重启后可读取；迁移版本化未做 |
| 模块/任务/步骤三级进度 | partial | 任务模型、SSE、前端 `TaskProgress` | 真实执行器/模块编排未实现 |
| 状态枚举/心跳/卡住判定 | partial | `task.Status` 八态；SQLite `heartbeat_at/stuck` | 运行时心跳与卡住扫描未实现 |
| 七种执行模式 | partial | `features[].mode` 枚举 | sync/async 有骨架；schedule/event/stream/interactive 未执行 |
| 事事有反馈 | partial | SSE + 事件结构 | 后端执行链路未全接入 TaskContext |

## 3. 版本适配与规则

| V4 要求 | 状态 | 落地位置 | 缺口/下一步 |
|---|---|---|---|
| 强/弱相关规则化 | partial | `entity.domain/type/tags`；文档规定 `applicability` | 当前 manifest 多数未写 `applicability`；规则引擎未实现 |
| 无适配卡片明确报错 | pending | 尚未实现 | 规则匹配器 + 错误码 |
| 规则/过滤可审计 | partial | `rules/` 目录、任务 artifact 表 | 运行时规则命中记录未实现 |

## 4. Workflow 与可视化

| V4 要求 | 状态 | 落地位置 | 缺口/下一步 |
|---|---|---|---|
| 顶层 workflow 定义 | done | `flow-*/workflow.yaml` + `00_manifest` | — |
| DAG 校验/高危确认 | done | `core-validator/validate.py` | — |
| Workflow 执行器 | pending | 尚未实现 | DAG runner、子查询/并发/重试 |
| DAG 可视化 | pending | 前端只有任务进度 | WorkflowGraph 组件 + API |

## 5. AI 与安全

| V4 要求 | 状态 | 落地位置 | 缺口/下一步 |
|---|---|---|---|
| 强 Schema/元数据 | partial | 00_manifest + JSON Schema + validator | schema 与运行时对象绑定未做 |
| Tool 化能力描述 | partial | `features[]` + `ai` 边界接口 | 未生成 Tool 描述 |
| 外部模型只读、人工确认 | partial | `core-backend/internal/ai` 只读接口 | 浏览器 Bridge、脱敏白名单、审计未实现 |
| 禁止外部模型执行 | done | 规则 + 只读接口 | 运行时鉴权未实现 |

## 6. 技术选型与部署

| V4 要求 | 状态 | 落地位置 | 缺口/下一步 |
|---|---|---|---|
| Go 单二进制 | done | `core-backend`；`go test/build` 通过 | 前端尚未 embed 进二进制 |
| SQLite WAL | done | `core-db/schema/001_init.sql`；`internal/store/sqlite.go` | 单 schema 启动执行；版本化 migration 未做 |
| Vue3/React 静态资源 | done | `core-frontend`；`npm build` 通过 | — |
| 插件目录/zip | partial | `ext-example` + manifest 模型 | 导入器/签名未实现 |
| 离线单目录部署 | pending | Makefile/配置示例 | systemd/一键部署脚本未实现 |

## 7. 开发、测试、发布流程

| 要求 | 状态 | 落地位置 | 缺口/下一步 |
|---|---|---|---|
| 开发流程 | done | `AGENTS.md` §7；`docs/agent/dev/rules.md` | 规则已可执行；真实功能待开发 |
| 校验器/CI | done | `core-validator`；`make validate` | 未接 Gitee CI 流水线 |
| 单元/集成测试 | partial | Go task/manifest tests；Python validator tests | 业务模块测试、集成/E2E 未覆盖 |
| 代码评审 | done | `docs/agent/review/rules.md` | review 仍是人工/agent 执行 |
| 发布/冻结/回滚 | done | `docs/agent/release/rules.md` | 未生成正式 release/tag |
| 文档更新/确认 | done | `AGENTS.md` §9；`docs/agent/*/rules.md` | 需持续执行 |
| 待确认/废弃/残留治理 | partial | 本文件 + `00_landing_decisions` | 需增加固定清理脚本/定期检查 |

## 8. 当前待决策

以下项需要 human 决策；每项必须有 owner、默认值、触发条件，不开放无限期。

| ID | 待决策 | 建议默认 | 触发条件 |
|---|---|---|---|
| P2 | 认证方式 | 反向代理鉴权优先 | 需要多人/远程访问时 |
| P3 | 插件签名/导入 | 目录导入 + 校验，zip 后置 | 有第一个外挂包时 |
| P4 | 浏览器 AI Bridge | 只读白名单 + 平台确认 | 本地模型/外部模型接入时 |
| P5 | 部署脚本 | systemd + 单目录脚本 | 首次发布前 |

- 未决策项不阻塞当前规则/骨架开发。
- 到触发条件仍未决策：按建议默认执行；若默认不可行，标记 `blocked` 并指定 human。
- 决策完成后从本表移入 `00_landing_decisions.md`，本表只保留未决项。

## 9. 缺口处理规则

- 每项 `partial/pending` 必须有 owner、下一步、验收命令。
- 同一要求只在本表出现一次；`00_landing_decisions` 只记录已决策，不复制本表。
- 需求变化时先更新本表，再改实现；不直接改 V4 基线正文。
- 过期/废弃项标 `archived` 并写替代；不从表里静默删除。
