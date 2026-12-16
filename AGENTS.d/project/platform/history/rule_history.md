<!--
status: active
owner: lead
updated: 2026-12-16
-->
# 规则历史

规则废弃或升级时追加一行：旧规则、替代规则、原因、日期。只追加，不改历史行。

| 日期 | 旧规则 | 替代 | 原因 |
|---|---|---|---|
| 2026-12-16 | `docs/` 容器 + `docs/platform` 平铺编号 | `AGENTS.d/`（`agent/`、`project/platform/`、`archive/`、`raw/`） | 与代码目录对齐；按用途分类；AGENTS 唯一入口 |
| 2026-12-16 | `docs/platform/README.md` 作为第二入口 | `AGENTS.md` §3 路由表 | 消除双入口与重复索引 |
| 2026-12-16 | `docs/platform/v4_landing_plan.md` 作为 active 基线 | `AGENTS.d/archive/v4_landing_plan.md`（archived） | 历史基线不再代表当前契约 |
| 2026-12-16 | `docs/platform/01_hard_rules.md` | `AGENTS.d/archive/hard_rules.md`（archived） | 内容已被 AGENTS 与 spec 覆盖 |
| 2026-12-16 | 待办散落于 compliance/domain/对话 | `AGENTS.d/project/platform/status/backlog.md` | 唯一工作待办账本 |
