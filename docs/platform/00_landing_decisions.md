<!--
status: active
owner: lead
updated: 2026-12-15
source: docs/platform/v4_landing_plan.md
-->
# V4 落地决策与待确认项

## 已落地的实现决策

| 编号 | 决策 | 理由 | 影响范围 |
|---|---|---|---|
| D1 | V4 根目录映射到 `project/platform/` | 保持 workspace 的 `docs/`、`outputs/` 与部署包分离 | 所有实体路径前缀为 `project/platform/`；部署时复制 `project/platform/` 内容 |
| D2 | 前端选 Vue3 + Vite | V4 允许 Vue3/React；Vue3 与任务进度组件契合 | `project/platform/core-frontend/` |
| D3 | manifest 用 JSON，workflow 用 YAML | V4 示例已区分；JSON 便于校验，YAML 便于编排 | `project/platform/` 树、`flow-*/workflow.yaml` |
| D4 | 开发期校验器用 Python | Go 已可用于后端；校验器保持 Python 轻量，后续可移植 Go | `project/platform/core-validator/` |
| D5 | SQLite 只提供 schema 与 Store 接口 | 避免在骨架阶段引入未 vendor 的驱动依赖 | `project/platform/core-db/`、`core-backend/internal/store/` |
| D6 | 后端 SSE 为默认进度通道，轮询为降级 | 满足 V4 的实时反馈硬规矩 | `project/platform/core-backend/internal/api/` |

原始附件仍保留在 `docs/temp/`（被 `.gitignore` 忽略，不入库）；基线副本为 `docs/platform/v4_landing_plan.md`。

## 落地差异与备选（待确认）

| 项 | 当前落地 | 替代方案 | 影响范围 |
|---|---|---|---|
| 项目根 | `project/platform/` 作为 V4 根 | V4 根直接放 workspace 根 | 需迁移全部路径并改 `AGENTS.md`；部署包边界变化 |
| 前端 | Vue3 + Vite | React + Vite | 仅替换 `core-frontend/`，任务 API 不变 |
| 校验器 | Python 开发期校验 | Go 校验器编入二进制 | 需 Go 工具链；CI 与运行时耦合更紧 |
| SQLite 驱动 | `store.Store` 接口 + schema | `modernc.org/sqlite` 纯 Go 驱动 | 需 vendor/下载依赖；影响单二进制构建 |
| 认证 | 暂未实现 | 平台内建 RBAC / 反向代理鉴权 | 影响 API、审计与操作确认链路 |

这些差异不改变 V4 主干；确认后再补实现，不先行改造架构。

## 仍待确认/下一阶段

- D5 的 SQLite 驱动选型（建议 `modernc.org/sqlite`，纯 Go、便于离线单二进制）。
- SQLite `Store` 适配器与 migration 执行（当前 schema + 接口 + 内存实现）。
- 校验器是否改为 Go（当前 Python 仅开发/CI 使用，不进入运行时）。
- workflow 执行器与 DAG 可视化（当前 YAML 定义、校验器、任务进度；无执行器/流程图）。
- 插件导入/注册加载器（当前统一 manifest 模型与扩展目录约定，无 zip 导入器）。
- 规则引擎运行时匹配（当前规则 YAML + validator，无 evaluator）。
- 定时/事件/长驻流式模式（当前任务 API + SSE 骨架）。
- 认证/授权模型（当前骨架未实现；V4 只要求预留权限边界）。
- 外挂插件包签名与导入格式（目录或 zip；当前只登记接口）。
- 浏览器 AI Bridge 的脱敏字段白名单与审计字段（当前只保留只读接口边界）。
- 一键部署/systemd 注册脚本（当前 Makefile + 示例配置）。

这些项不改变 V4 主干；确认后再补实现，不先行改造架构。
