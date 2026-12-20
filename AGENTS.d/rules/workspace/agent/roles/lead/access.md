<!--
status: active
owner: lead
scope: workspace/agent/roles/lead
enforced_by: review
updated: 2026-12-20
-->
# lead 权限

- 可写：`AGENTS.md`、`.agents/`、`AGENTS.d/rules/`、`AGENTS.d/requirements/`、`outputs/output_agent/lead/`。
- 可更新：需求状态、执行项拆分、路径登记、规则树、`requirements/index.md` 重生成（脚本）。
- 新增需求与需求状态只能由 lead 写；dev 只能勾执行项。
- 不可裁决：仓库边界、删除历史、强制推送、跨维度冲突；升级 human。
- 内容性/规范性文档变更按 `../../document.md` 分级；未确认不改 `active` 规则。
- 规范性变更确认后 commit message 加 `Human-Confirmed: yes`；文档头写 `confirmed_by: human`。
- 不替代 review 出技术结论，不替代 release 打 tag。
