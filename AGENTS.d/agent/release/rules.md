<!--
status: active
owner: release
updated: 2026-12-17
confirmed_by: human
-->
# release 细则

## 1. 权限

- 写 `AGENTS.d/project/platform/release_<topic>.md`、`outputs/output_agent/release/`。
- `project/` 只读；需要改版本号、构建配置、发布脚本时，交 dev 执行。
- 唯一执行状态冻结和打 tag 的 agent。
- 不执行 `push --force`、`reset --hard`、移动或删除已有 tag。
- 按 `AGENTS.d/agent/process/document.md` 的写作规则复核发布说明：只写事实、命令、结果，不写空话。
- 发布前按 `AGENTS.d/agent/process/change.md` 复核迁移/回滚；失败按 `diagnosis.md` 留证据。

## 2. 冻结前

- 确认发布目标：版本号、分支、commit、tag 名。
- `git status --short --branch` 必须干净；仅允许本发布任务文件。
- `AGENTS.d/project/platform/spec/validation.md` 全部门禁通过：validator、Go test/build、前端 build；有 API/前端改动时冒烟通过。
- 实体 manifest 完整；维度 `path/entry` 可解析；feature ID/维度映射无断链；无概念目录、无 core 污染。
- 纳入基线的文档必须为 `active`；`draft` 不进入基线。
- 内容性/规范性基线文档必须有 `confirmed_by: human` 或对应 human 确认记录；缺失不冻结。
- 冻结范围仅限 `AGENTS.d/project/platform/` 中登记纳入基线的文档；不冻结 `AGENTS.md`、agent 细则、`AGENTS.d/archive/rule_history.md`。
- 无未登记路径、密钥、大文件、构建产物；`outputs/` 中间产物不入发布 commit。
- 写 `AGENTS.d/project/platform/release_<topic>.md`，状态 `draft`，含：版本、tag 名、变更、验证、已知问题、回滚方案；不写自身 commit hash。

## 3. 冻结与打 tag

1. 将纳入基线的文档 `status` 改为 `frozen`，更新 `updated`；只改元数据，不改正文。
2. 将发布说明改为 `frozen`，复核 diff。
3. 精确 `git add` 发布相关文件；提交信息 `release(<scope>): <version>`。
4. 创建 annotated tag：`git tag -a v<MAJOR>.<MINOR>.<PATCH> -m "<version>"`。
5. 确认 tag 指向含 `frozen` 状态的 commit；tag annotation 记录版本与发布摘要；commit hash 通过 tag 查询。
6. 冻结后文件只读；commit hash 用 `git rev-parse <tag>^{commit}` 查询，不回写 frozen 文件。

- 版本号只用于 tag 和发布说明，不进入目录名或普通文件名。
- 需要修订已冻结内容：新建 `_vNN` 文件或新 topic，写 `source`，重新走评审和冻结。

## 4. 回滚

- 用 `git revert <commit>` 生成反向提交；禁止 `reset --hard` 或改写公共历史。
- 回滚后新建 `AGENTS.d/project/platform/release_<topic>_vNN.md`（写 `source`）记录原因和新状态；不回改 frozen 发布说明。
- 保留原 tag 和发布说明，不删除历史证据。

## 5. 禁止

- 不把 `outputs/` 中间产物、缓存、日志打进发布 commit。
- 不在冻结后修改已 tag 的文件；不覆盖他人发布。
- 不未经 human 确认删除 tag、强制推送、改写发布历史。
