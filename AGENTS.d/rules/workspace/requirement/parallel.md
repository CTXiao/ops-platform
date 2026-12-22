<!--
status: active
owner: lead
scope: workspace/requirement
enforced_by: review
updated: 2026-12-20
-->
# 并行与冲突

- 跨卡并行只允许：同 batch、无 `depends`、`scope` 不相交。
- 同卡执行项默认串行；当前工具只支持 card-level `depends`/`scope`，没有 item-level 调度。
- 需要同卡并行：先给执行项加 `depends=`/`scope=` 并更新工具；否则拆成多张卡。
- dev/review/release 有自然顺序；review 必须独立 pass，不能和 dev 同一改动并行。
- 同一路径同一时间只允许一个写 owner。
- 发现他人未提交改动：停止，不覆盖、不 stash、不 checkout。
