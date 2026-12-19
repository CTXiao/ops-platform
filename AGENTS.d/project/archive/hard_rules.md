<!--
status: archived
owner: lead
updated: 2026-12-16
source: AGENTS.d/project/archive/v4_landing_plan.md
superseded_by: AGENTS.d/project/platform/requirement/013_v4compliance.md
-->
# 平台硬规矩（V4 可执行版）

> 已归档：可执行约束已并入 `AGENTS.md` 与 `AGENTS.d/agent/spec/`；本文件仅作历史参考。

1. 唯一树状真相源：新增实体/能力/场景必须进入 `project/platform/` 的固定命名空间；跨对象编排进入 `flow/<context>/<entity>`。
2. 插件与内置场景统一：同一 manifest/能力卡片模型；内置仅默认启用，外挂需导入校验。
3. 一切执行任务化：Task → Node → Step，状态至少覆盖 `pending/running/success/failed/timeout/blocked/skipped/cancelled`。
4. 前端必须显示总进度、模块进度、任务列表、步骤详情、卡住/超时/失败原因；禁止只有总百分比。
5. 版本强/弱相关由 manifest 的 `applicability` 声明，由规则引擎匹配；无匹配明确报错，禁止静默跳过。
6. 采集/巡检/排查/操作统一走 `raw → filter → refine → match → associate` 流水线，中间结果可追踪。
7. 跨对象复杂场景用 `flow/<context>/<entity>/workflow.yaml` 编排；workflow 只引用能力，不重复实现能力。
8. 多 K8s/多 MySQL 实例按资源实例 + 标准字段管理，禁止写死单实例。
9. 离线部署单目录、SQLite、Go 单二进制、一键注册服务；不在现网拉包。
10. 为 AI 预留强 Schema、元数据、Tool 化、只读受控接口；外部模型不直连内网、不自动执行。
11. 简化关联：树节点 + 资源实例标准字段，不建多套复杂关系模型。
12. 文档不单独漂移：节点 manifest 即手册、检查标准、能力声明；改能力必须同次改 manifest。
