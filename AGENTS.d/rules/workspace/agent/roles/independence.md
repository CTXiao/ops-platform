<!--
status: active
owner: lead
scope: workspace/agent/roles
enforced_by: review
updated: 2026-12-20
-->
# 独立性

- 实现帽与评审帽不能同一个 pass 自批。
- 低风险 self-review 必须在结论中标注；高风险（schema/spec/安全/历史/规则结构）要求独立评审会话或 agent。
- review 不改代码、不改卡、不“顺手修复”；发现问题写报告。
- release 只冻结、打 tag、写发布说明，不改代码。
- 同一路径同一时间只给一个写 agent；review 只读。
