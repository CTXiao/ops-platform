<!--
status: active
owner: lead
updated: 2026-12-15
source: docs/platform/v4_landing_plan.md
-->
# Ops Platform V4 落地骨架

本目录是 V4 架构的项目级落地入口。V4 基线见 `docs/platform/v4_landing_plan.md`；架构冲突以该基线为准。

> 当前仓库处于迁移期：实际代码仍在 legacy `project/` 路径；目标模型见 `AGENTS.md` §1.1。迁移完成前，新增实体不得落入概念目录。

## 根目录映射

- V4 的 `ops-platform/` 根映射为工作区的 `project/`。
- `project/platform/`：Go 内核、前端壳、SQLite schema、校验器。
- `project/`：唯一真相源；根 manifest + 各层 manifest 即卡片/手册/检查标准。
- `project/workflows/`：跨对象穿透工作流，只编排、不重复实现能力。
- `project/extensions/`：外挂插件包导入目录；默认不随代码提交。
- `project/data/`、`project/bin/`：运行数据与构建产物，默认不入库。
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
python project/platform/validator/validate.py --root project
python -m unittest discover -s project/platform/validator -p "test_*.py"
```

## 快速启动

```bash
# 后端（需 Go 1.22+）
cd project/platform/backend
go run ./cmd/ops-platform -tree ../.. -web ../frontend-shell/dist

# 前端（需 Node 20+）
cd project/platform/frontend-shell
npm install
npm run build
```

## 目录职责

- `project/manifest.json`：根层级、命名和校验约束。
- `project/**/manifest.json`：节点手册、对象 schema、适用性、能力卡片、检查项。
- `project/workflows/*.yaml`：DAG、数据流、人工确认、输出结构。
- `project/platform/db/schema/001_init.sql`：任务、步骤、资产、插件、审计表。
- `docs/platform/00_landing_decisions.md`：落地决策、备选方案与待确认项。
- `docs/platform/rule_history.md`：旧规则归档记录。
- `project/platform/validator/validate.py`：启动/CI 校验入口。
