<!--
status: active
owner: lead
updated: 2026-12-17
confirmed_by: human
-->
# Git 流程

## 开工

- `git rev-parse --show-toplevel` 必须等于工作区根。
- `git status --short --branch` 记录分支、HEAD、未提交改动。
- 有非本任务改动：停止，不覆盖、不 stash、不 checkout。

## 提交

- 只 `git add <精确路径>`；禁止 `git add -A`、`git add .`。
- 一次 commit 只做一个任务或一个目录主题；不混无关输出、格式化、顺手修复。
- 提交信息：`<type>(<scope>): <summary>`；type 取 `docs|feat|fix|chore|release`。
- 示例：`docs(agents): split naming rules out of AGENTS`。
- 重命名用 `git mv`；删除前查引用；不删他人未提交内容。
- 提交前必须通过 `AGENTS.d/project/platform/spec/validation.md` 的全部门禁。

## 跟踪范围

- 入库：`project/` 源码与构建配置、`AGENTS.md`、`.gitignore`、`.agents/skills/`、`AGENTS.d/`（`raw/` 除外）、已登记留存文件。
- 不入库：`outputs/` 中间产物、`AGENTS.d/raw/`、缓存、日志、大文件、密钥、真实凭据。
- 需要留存 `outputs/`：先登记路径，再由 lead 精确放行 `.gitignore`；禁止 `git add -f`。

## 分支与远端

- 不自行切分支、merge、rebase、push，任务明确要求除外。
- 未经 human 确认不执行 `push --force`、`reset --hard`、`clean -fd` 或公共历史改写。
- 推送失败：保留本地 commit，报告远端错误；未成功不得声称已推送。
- 回滚只 `git revert`；不删除 tag、不改写历史。

## 禁止

- 子仓库、嵌套 `.git`。
- 提交生成物、缓存、日志、密钥、生产数据。
- 用 `outputs/` 兜底源码或文档。
