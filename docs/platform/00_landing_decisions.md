<!--
status: active
owner: lead
updated: 2026-12-16
source: docs/platform/v4_landing_plan.md
confirmed_by: human
-->
# 落地决策

本文件只记录已决策项；未决项、合规缺口、下一步统一见 `docs/platform/07_v4_compliance.md`。

## 已决策

| ID | 决策 | 影响范围 | 未采用备选 |
|---|---|---|---|
| D1 | V4 根 = `project/platform/` | 部署复制 `project/platform/`；`project/` 只是容器 | 根放 workspace 根 |
| D2 | 前端 = Vue3 + Vite | `core-frontend/` | React + Vite |
| D3 | manifest JSON v2；workflow YAML | 实体/维度 `00_manifest.json`；`flow-*/workflow.yaml` | 统一 YAML |
| D4 | 开发期校验器 = Python | `core-validator/`；不进入运行时 | Go 校验器 |
| D5 | SQLite WAL + `modernc.org/sqlite` + `store.Store` 适配器 | `core-db/`、`core-backend/internal/store/`、`data/ops-platform.db` | 暂缓 SQLite，先用内存 |
| D6 | SSE 默认进度，轮询降级 | `core-backend/internal/api/` | WebSocket 默认 |
| D7 | module 用 `mod-<context>-<subject>`；context 取 `server/network/os/service/cluster/cloud` | 实体目录、模块 manifest、feature ID | 按动作命名为 `mod-collect-*` |

原始附件保留在 `docs/temp/`（忽略、不入库）；基线副本为 `docs/platform/v4_landing_plan.md`。

## 决策规则

- 已决策项变更：先改本表，再改实现/文档；同次更新 `updated`。
- 未决项只写 `07_v4_compliance.md` §8，不在此复述。
- 决策失效：标 `archived` 并写替代，不静默删除。
- 新增待确认项必须带 owner、建议默认、触发条件；无触发条件不得登记。
