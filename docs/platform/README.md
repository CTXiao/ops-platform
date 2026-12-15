<!--
status: active
owner: lead
updated: 2026-12-15
source: docs/platform/v4_landing_plan.md
-->
# Ops Platform V4 落地骨架

本目录是 V4 架构的项目级落地入口。V4 基线见 `docs/platform/v4_landing_plan.md`；架构冲突以该基线为准。

## 根目录映射

- V4 的 `ops-platform/` 根映射为工作区的 `project/platform/`。
- `project/platform/`：唯一开发根、唯一树根；`00_manifest.json` 为根卡片。
- `core-*`：平台内核组件；`mod-*`：功能模块；`flow-*`：工作流；`ext-*`：外挂包。
- `conf/`、`data/`、`bin/`：配置、运行数据、构建产物；`data/bin` 仅 manifest 入库。
- 工作区根 `docs/`、`outputs/` 仍用于 workspace 级规范与过程产物，不进入部署包。

## 关键落地决策

- 前端壳选 Vue3 + Vite；V4 允许 Vue3/React，选 Vue3 作为落地实现。
- 后端核心 Go 1.22+；当前骨架不引入第三方依赖，SQLite 通过 `store.Store` 接口预留。
- 开发期校验器用 Python 3 + PyYAML，运行时不依赖 Python；CI 可调用同一脚本。
- manifest 用 JSON；workflow 用 YAML；两者均有 schema 文档和模板。
- 所有执行必须任务化，进度按 module → task → step 分层；后端提供 SSE 通道。
- 外部 AI 只做只读上下文与建议，执行必须回平台人工确认；骨架预留 `ai/` 边界，不直连内网。

## 快速校验

```bash
python project/platform/core-validator/validate.py --root project/platform
python -m unittest discover -s project/platform/core-validator -p "test_*.py"
```

## 快速启动

```bash
# 后端（需 Go 1.22+）
cd project/platform/core-backend
go run ./cmd/ops-platform -tree .. -web ../core-frontend/dist

# 前端（需 Node 20+）
cd project/platform/core-frontend
npm install
npm run build
```

## 目录职责

- `project/platform/00_manifest.json`：根层级、命名和校验约束。
- `project/platform/**/00_manifest.json`：实体/维度卡片、feature 映射、检查项。
- `project/platform/flow-*/workflow.yaml`：DAG、数据流、人工确认、输出结构。
- `project/platform/core-db/schema/001_init.sql`：任务、步骤、资产、插件、审计表。
- `docs/platform/00_landing_decisions.md`：落地决策、备选方案与待确认项。
- `docs/platform/rule_history.md`：旧规则归档记录。
- `project/platform/core-validator/validate.py`：启动/CI 校验入口。
