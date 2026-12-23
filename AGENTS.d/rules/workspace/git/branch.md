<!--
status: active
owner: lead
scope: workspace/git
enforced_by: review
updated: 2026-12-22
-->
# 分支与回滚

- 开工先 `git rev-parse --show-toplevel` 必须等于工作区根；`git status --short --branch` 记录分支、HEAD 与未提交改动。
- 有非本任务改动：停止，不覆盖、不 stash、不 checkout。
- 分支模型固定为 `main`（受保护）+ `dev`（集成）+ 功能分支；不新增第三条长期分支。
- `main` 只接受来自 `dev` 的发布 PR；禁止直接 push、禁止 force push。
- `dev` 单人阶段允许本地直接提交并 push，前提是 `make gate` 通过；human 宣布进入多人阶段后改为只接受功能分支 PR。
- 多人阶段开始前必须把 `dev` 设为保护分支，禁止直接 push。
- 功能分支从 `dev` 切出，命名 `<type>/<topic>`，小写，不写版本号。
- 紧急修复用 `hotfix/<topic>` 从 `main` 切出，PR 合入 `main` 后必须再 PR 回 `dev`。
- 已推送的共享分支禁止 rebase；与 `dev` 冲突在功能分支上 merge `dev` 解决。
- 合并后删除远端功能分支；本地分支随任务结束删除。
- 保护分支启用前已存在的本地提交，先经功能分支 PR 进入 `dev`，再走发布 PR；禁止借迁移直接推送 `main`。
- 本地提交默认执行，无需逐次确认；一个主题一个提交，提交前跑 `make gate`。
- 推送按批执行：一个主题完成、门禁通过或 human 要求时，一次推送全部就绪分支。
- 回滚只 `git revert`；不删除 tag、不改写公共历史。
