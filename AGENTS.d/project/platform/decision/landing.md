<!--
status: active
owner: lead
updated: 2026-12-16
source: AGENTS.d/archive/v4_landing_plan.md
confirmed_by: human
-->
# 落地决策

本文件只记录已决策项。未决项与工作待办见 `AGENTS.d/project/platform/status/backlog.md`；需求状态见 `status/compliance.md`。

## 已决策

| ID | 决策 | 影响范围 | 未采用备选 |
|---|---|---|---|
| D1 | V4 根 = `project/platform/` | 部署复制 `project/platform/`；`project/` 只是容器 | 根放 workspace 根 |
| D2 | 前端 = Vue3 + Vite | `core/shell/` | React + Vite |
| D3 | manifest JSON v2；workflow YAML | 实体/维度 `00_manifest.json`；`flow/<context>/<entity>/workflow.yaml` | 统一 YAML |
| D4 | 开发期校验器 = Python | `tooling/validator/`；不进入运行时 | Go 校验器 |
| D5 | SQLite WAL + `modernc.org/sqlite` + `store.Store` 适配器 | `core/store/`、`data/ops-platform.db` | 暂缓 SQLite，先用内存 |
| D6 | SSE 默认进度，轮询降级 | `core/api/` | WebSocket 默认 |
| D7 | 目录 = 固定命名空间（`core/module/flow/extension/tooling`）+ 叶子实体；名称无分隔符，层级只用 `/` | 实体路径、manifest ID、feature ID | 名称内编码分类或使用 `-`/`_` |
| D8 | 认证需要，方法默认反向代理鉴权优先 | `core/api`、部署层 | 内建鉴权（暂不做） |
| D9 | 插件导入与部署形态暂缓，无明确需求时不定方案 | `core/plugin`、`tooling` | 先定方案再实现 |
| D10 | manifest `description` 用单句文本成分（做什么；不做什么），不拆结构化字段 | `spec/manifest.md`、validator、70 个 manifest | `purpose/scope_in/scope_out` 三字段 |

历史架构基线已归档：`AGENTS.d/archive/v4_landing_plan.md`；外部原始附件在 `AGENTS.d/raw/`，忽略不入库。

## 决策规则

- 已决策项变更：先改本表，再改实现/文档；同次更新 `updated`。
- 未决项只写 `status/backlog.md`，不在此复述。
- 决策失效：标 `archived` 并写替代，不静默删除。
- 新增待确认项必须带 owner、建议默认、触发条件；无触发条件不得登记。
