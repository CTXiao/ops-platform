<!--
status: active
owner: lead
updated: 2026-12-16
source: docs/platform/v4_landing_plan.md
-->
# Ops Platform V4 落地骨架

本目录是 V4 架构的项目级落地入口。V4 基线见 `docs/platform/v4_landing_plan.md`；架构冲突以该基线为准。

## 根目录映射

- V4 的 `ops-platform/` 根映射为工作区的 `project/platform/`。
- `project/platform/`：唯一开发根、唯一树根；`00_manifest.json` 为根卡片。
- `core/`：平台内核 context；`module/<context>/<entity>`：功能模块；`flow/<context>/<entity>`：工作流；`extension/`：外挂包；`tooling/`：校验/检查工具。
- `conf/`、`data/`、`bin/`：配置、运行数据、构建产物；`data/bin` 仅 manifest 入库。
- 工作区根 `docs/`、`outputs/` 仍用于 workspace 级规范与过程产物，不进入部署包。

## 决策与合规

- 已决策项：[`00_landing_decisions.md`](00_landing_decisions.md)。
- V4 合规矩阵、缺口、待决策项：[`07_v4_compliance.md`](07_v4_compliance.md)。
- 未决项只在 07 §8 维护，本文件不复述。

## 快速校验

```bash
cd project/platform && make check
# Windows: project/platform/tooling/check/check.ps1
```

## 快速启动

```bash
# 后端（需 Go 1.26+）
cd project/platform/core
go run ./cmd/ops-platform -tree .. -web shell/dist -db ../data/ops-platform.db -schema store/schema/001_init.sql

# 前端（需 Node 20+）
cd project/platform/core/shell
npm install
npm run build
```

## 目录职责

- `project/platform/00_manifest.json`：根层级、命名和校验约束。
- `project/platform/**/00_manifest.json`：实体/维度卡片、feature 映射、检查项。
- `project/platform/flow/<context>/<entity>/workflow.yaml`：DAG、数据流、人工确认、输出结构。
- `project/platform/core/store/schema/001_init.sql`：任务、步骤、资产、插件、审计表。
- `docs/platform/00_landing_decisions.md`：已决策项。
- `docs/platform/07_v4_compliance.md`：V4 合规矩阵、缺口与待决策项。
- `docs/platform/08_server_acceptance.md`：服务器接维验收范围与流程设计。
- `docs/platform/09_requirement_flow.md`：新需求分类与方案判定。
- `docs/platform/10_change_flow.md`：变更、迁移、兼容、回滚。
- `docs/platform/11_diagnosis_flow.md`：故障诊断与回归。
- `docs/platform/rule_history.md`：旧规则归档记录。
- `project/platform/tooling/validator/validate.py`：启动/CI 校验入口。
