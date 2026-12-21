<!--
status: accepted
owner: lead
batch: B03
labels: compliance, v4
priority: p2
targets: project
updated: 2026-12-21
hold: 暂缓，等交付清理完成
design: project/core/store/association.md
source: human 2026-12-16：V4 硬规矩是否落地需要可勾选的清单，而不是覆盖度快照；2026-12-18 human 决定暂不开展
-->

# V4 硬规矩落地

## 目标

把 V4 的 12 条硬规矩中的 10 条（插件项随 009、部署项随 011 暂缓）变成可勾选的验收清单，用勾选状态代替维护覆盖度快照。

本卡是需求卡，不是独立状态快照；能力状态以 manifest、需求卡和本卡执行项为准，不再新建 `status/` 文件。

## 暂缓说明

2026-12-18 human 决定：V4 清单尚不成熟，暂不开展，不排期、不新建孤儿卡。保留已勾选的 4 条与现有 10 条基线；恢复时重新评估清单范围与剩余项，不按当前勾选状态直接收口。

2026-12-21 human 决定：保留本卡作为已执行记录；零执行的 005/007/008 直接删除；本卡原引用 007/008 的括注一并清理，仍保持暂缓。

## 范围

- 包含：V4 硬规矩的落地判断与证据位置。
- 不含：V4 背景与推导过程（见 `AGENTS.d/rules/workspace/project/_archive/v4_landing_plan.md`）。

## 验收

- 每条硬规矩都有明确落地状态与证据位置。
- 全部勾选后，V4 基线能力视为已覆盖。

## 执行项

- [x] 唯一树状真相源 | owner=lead | 状态=done | 验收=manifest 树 + validator 通过
  - 证据：`project/00_manifest.json`、`tooling/validator`。
- [ ] 一切执行任务化 | owner=dev | 状态=open | 验收=任务按 node/step 推进并可查状态
  - 证据：`core/runtime`；执行器未实现。
- [ ] 前端展示总进度与失败原因 | owner=dev | 状态=open | 验收=页面可见模块/步骤/失败原因
  - 证据：`core/shell` 现有 `TaskProgress`；缺模块级视图。
- [ ] 版本强弱相关规则化 | owner=dev | 状态=open | 验收=按 applicability 匹配，无匹配报错
  - 证据：`applicability` 字段已有；匹配器未实现。
- [ ] 采集流水线 raw→filter→refine→match→associate | owner=dev | 状态=open | 验收=每步产物可追踪
  - 证据：`AGENTS.d/rules/workspace/project/core/runtime/task.md` 定义。
- [x] 跨对象编排只引用能力 | owner=lead | 状态=done | 验收=workflow capability 必须解析到 feature
  - 证据：`flow/*/workflow.yaml` + validator。
- [ ] 多实例按资源实例 + 标准字段 | owner=dev | 状态=open | 验收=实例注册与标准字段 API 可用
  - 证据：`entity` + SQLite `asset` 表；实例 API 未实现。
- [ ] AI 只读边界与人工确认 | owner=dev | 状态=open | 验收=外部模型只拿白名单字段，执行需确认
  - 证据：`AGENTS.d/rules/workspace/project/core/ai/ai.md`、`core/ai`。
- [x] 简化关联：树节点 + 资源实例 | owner=lead | 状态=done | 验收=不引入第二套关系模型
  - 证据：`AGENTS.d/rules/workspace/project/core/store/association.md`；`core/store/schema/001_init.sql` 只有 `asset`，无关系表。
- [x] manifest 即手册，改能力同次改 manifest | owner=lead | 状态=done | 验收=validator + schema 强制
  - 证据：`tooling/validator`。

> 插件与部署项分别随 009/011 `dropped`，不计入当前 10 条基线；以后补卡再加回。

## 关联

- 文档：`AGENTS.d/rules/workspace/project/_archive/v4_landing_plan.md`（历史基线）、`AGENTS.d/rules/workspace/project/manifest.md`
