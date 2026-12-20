<!--
status: active
owner: lead
scope: workspace/requirement
enforced_by: consistency
updated: 2026-12-20
-->
# 需求归档

- `done`/`dropped` 卡移入 `AGENTS.d/requirements/archive/`，保留文件名，不迁移格式。
- 归档卡只读；不修改内容，不为归档重写卡头。
- `index.md` 只列 active 卡；归档卡不计入状态计数。
- `consistency.py` 解析归档卡，用于决策 `来源需求`、执行项 `阻塞/解除` 引用校验。
- 归档前确认没有 active 文档依赖其内容；依赖改为引用规则或保留卡内结论。
- 不删除需求卡；历史由 Git 与 archive 保留。
- 需求归档不移动 `requirements/decision.md`；决策历史单文件保存。
