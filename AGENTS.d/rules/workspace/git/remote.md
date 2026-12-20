<!--
status: active
owner: lead
scope: workspace/git
enforced_by: review
updated: 2026-12-20
-->
# 远端

- 不自行 push，任务明确要求除外。
- 未经 human 确认不执行 `push --force` 或公共历史改写。
- 推送失败：保留本地 commit，报告远端错误；未成功不得声称已推送。
- 远端地址变更需 human 确认；不新增第二个 remote。
