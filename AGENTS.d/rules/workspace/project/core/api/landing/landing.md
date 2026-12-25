<!--
status: active
owner: lead
scope: workspace/project/core/api/landing
enforced_by: review
updated: 2026-12-25
-->
# landing

- 本包只定义项目接维领域类型、匹配/确认纯函数与持久化接口，不依赖 api 根包或 internal 包。
- 证据是项目内观测记录；候选按 `(project_id,address)` 稳定，匹配只读取声明信号；未匹配与待确认必须显式保留。
- `Reconcile` 只刷新证据统计与匹配，不覆盖 `confirmed/rejected` 人工结论；最新观测信号用于漂移判断，历史证据不丢失。
- 持久化实现位于 `core/internal/store`（SQLite/Memory），API 根包只负责项目校验、响应投影与执行记录。
