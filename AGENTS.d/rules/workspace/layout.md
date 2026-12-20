<!--
status: active
owner: lead
scope: workspace
enforced_by: review
updated: 2026-12-20
-->
# 工作区放置

- `AGENTS.d/` 只保留 `requirements/` 与 `rules/` 两个目录；禁止新增其他顶层维度。
- `AGENTS.d/` 根与 `outputs/` 根禁止放散文件；临时产物必须放 `outputs/`。
- 工作区根白名单、唯一入口、Git 根由 `AGENTS.md` §1 持有；本文件禁止重复。
