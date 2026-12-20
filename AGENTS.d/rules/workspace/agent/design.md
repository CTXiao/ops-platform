<!--
status: active
owner: lead
scope: workspace/agent
enforced_by: review
updated: 2026-12-20
-->
# 设计流程

- 设计 = 当前方案真相；binding 设计放 `rules/workspace/project/**`，非绑定的计划/备选/历史放 `requirements/`。
- 需求卡 `design:` 指向 binding 规则文件，相对 `rules/workspace/`；不得指向 requirements。
- 单需求内联设计写卡内 `## 设计`；跨需求设计落 `rules/workspace/project/`。
- 同一 subject 只一份 active；换方案时新建文件并写 `superseded_by`，旧文件 `archived`；局部修订原地改 `active` 并更新 `updated`。
- 设计只写现在是什么，不写下一步做什么；执行项在需求卡。
- 设计不复制决策表、需求目标/范围/验收；只引用 ID 或路径。
- 改 binding 设计属于内容性/规范性变更，按 `../document/lifecycle.md` 分级处理。
- 禁止保留两份同 subject 的 active 设计；禁止删除旧设计。
