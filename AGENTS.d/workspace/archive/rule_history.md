<!--
status: archived
owner: lead
updated: 2026-12-17
-->
# 规则历史（已归档）

> 一次性迁移日志，已冻结；后续规则变更看 Git 与 `decision.md`，本文件不再追加。

规则废弃或升级时追加一行：旧规则、替代规则、原因、日期。只追加，不改历史行。

| 日期 | 旧规则 | 替代 | 原因 |
|---|---|---|---|
| 2026-12-16 | `docs/` 容器 + `docs/platform` 平铺编号 | `AGENTS.d/`（`agent/`、`project/platform/`、`archive/`、`raw/`） | 与代码目录对齐；按用途分类；AGENTS 唯一入口 |
| 2026-12-16 | `docs/platform/README.md` 作为第二入口 | `AGENTS.md` §3 路由表 | 消除双入口与重复索引 |
| 2026-12-16 | `docs/platform/v4_landing_plan.md` 作为 active 基线 | `AGENTS.d/project/archive/v4_landing_plan.md`（archived） | 历史基线不再代表当前契约 |
| 2026-12-16 | `docs/platform/01_hard_rules.md` | `AGENTS.d/project/archive/hard_rules.md`（archived） | 内容已被 AGENTS 与 spec 覆盖 |
| 2026-12-16 | 待办散落于 compliance/domain/对话 | `AGENTS.d/project/platform/status/backlog.md` | 唯一工作待办账本 |
| 2026-12-16 | 手写 manifest 骨架；模板放 `tooling/validator/template` 且未被使用 | `tooling/scaffold`（模板 + 渲染脚本） | 模板与校验分离；消除手写漂移 |
| 2026-12-16 | JSON Schema 只作展示，未参与校验 | validator 强制执行 node/workflow schema，`additionalProperties: false` | 结构单一来源；拒绝未知字段 |
| 2026-12-16 | AGENTS 内含命名全文、文件头、归档细则 | `AGENTS.d/agent/spec/naming.md`、`process/document.md` | 按需索引；AGENTS 只留摘要与路由 |
| 2026-12-16 | 角色隐含推断，未定义选择标准 | `AGENTS.md` §3.2 | 角色由会话预设决定；未声明只读 |
| 2026-12-16 | AGENTS 按主题平铺 11 节，路由与流程分散 | `AGENTS.md` 6 节：边界、目录、路由、工作流、红线、AI 效率 | 同类合并；文档规则移入 `process/document.md` |
| 2026-12-16 | 需求只存在于对话与 backlog，无需求目录与清单 | `requirement/index.md` + 需求卡 + `tooling/check/consistency.py` | 讨论结论转需求；待办必须挂需求 |
| 2026-12-16 | 计划用 `purpose/scope_in/scope_out` 拆分 `description` | 单句文本成分：做什么；不做什么，由 validator 强制 | 避免为一句描述增加结构化字段 |
| 2026-12-16 | 需求状态写清单表，执行项写 `status/backlog.md`，用 A/D 编号互链 | 卡即 issue：front matter 存状态，执行项写卡内，`index.md` 生成物 | 去掉第二套编号与第二个文件，减少漂移 |
