<!--
status: active
owner: lead
scope: workspace/git
enforced_by: review
updated: 2026-12-22
-->
# 远端

- 只 push 自己的功能分支；单人阶段可直接 push `dev`，禁止直接 push `main`。
- 推送自己的功能分支默认执行，无需逐次确认；按批一次推完。
- 未经 human 确认不执行 `push --force`；已共享分支一律禁止强推。
- 推送失败：保留本地 commit，报告远端错误；未成功不得声称已推送。
- 远端地址变更需 human 确认；不新增第二个 remote。
- 拉取用 `git fetch origin`，不自动 merge；`dev` 落后时由任务分支自行合并。
