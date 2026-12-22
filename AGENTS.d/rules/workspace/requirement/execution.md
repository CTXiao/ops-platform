<!--
status: active
owner: lead
scope: workspace/requirement
enforced_by: consistency
updated: 2026-12-21
-->
# 执行项

- B06+ 卡的执行项写在 `## 标准需求卡` 的 `execution_items`；legacy 卡（`batch<B06`）写在 `## 执行项`，一行一项。
- legacy 行格式：`- [ ] 标题 | owner=… | 状态=open|doing|blocked | 验收=…`。
- B06+ 项字段：`title`、`owner`、`status`、`acceptance` 必填；`blocked` 另需 `blocked_by`（三位卡号）；可选 `target`、`hat`、`action`、`unblock`。
- 一条需求可拆多条；同一执行项只归属一条需求。
- 没有需求就没有执行项；临时结构清理也要先登记需求。
- 完成后把 `status` 改 `done`；需求 `done` = 全部执行项 `status=done` 且验收通过。
- `blocked` 必填 `blocked_by`；`unblock` 写解除条件或依赖需求号，可选。
- `target`/`hat`/`action` 用于收窄卡级集合；未写则继承卡头。
- 同卡执行项默认串行；需要并行时先拆卡，见 `parallel.md`。
- 字段之外的原因写入同轮 AI 分析或 `open_questions`，不新增字段。
