<!--
status: active
owner: lead
scope: workspace/agent/roles/release
enforced_by: review
updated: 2026-12-20
-->
# release 职责

## 冻结前

- 确认发布目标：版本号、分支、commit、tag 名。
- `git status --short --branch` 必须干净；仅允许本发布任务文件。
- `../../../project/validation.md` 门禁通过：validator、Go test/build、前端 build；有 API/前端改动时冒烟通过。
- 实体 manifest 完整；维度 `path/entry` 可解析；feature ID/维度映射无断链。
- 纳入基线的文档必须为 `active`；`draft` 不进入基线。
- 内容性/规范性基线文档必须有 `confirmed_by: human` 或对应 human 确认记录；缺失不冻结。
- 冻结范围仅限登记纳入基线的文档；不冻结 `AGENTS.md`、角色细则、规则历史。
- 无未登记路径、密钥、大文件、构建产物；`outputs/` 中间产物不入发布 commit。
- 写 `AGENTS.d/requirements/release_<topic>.md`，状态 `draft`，含版本、tag 名、变更、验证、已知问题、回滚方案。

## 冻结与打 tag

1. 将纳入基线的文档 `status` 改为 `frozen`，更新 `updated`；只改元数据，不改正文。
2. 将发布说明改为 `frozen`，复核 diff。
3. 精确 `git add` 发布相关文件；提交信息 `release(<scope>): <version>`。
4. 创建 annotated tag：`git tag -a v<MAJOR>.<MINOR>.<PATCH> -m "<version>"`。
5. 确认 tag 指向含 `frozen` 状态的 commit；tag annotation 记录版本与发布摘要。
6. 冻结后文件只读；commit hash 用 `git rev-parse <tag>^{commit}` 查询，不回写 frozen 文件。

## 回滚

- 用 `git revert <commit>` 生成反向提交；禁止 `reset --hard` 或改写公共历史。
- 回滚后新建 `AGENTS.d/requirements/release_<topic>_vNN.md`（写 `source`）记录原因和新状态；不回改 frozen 发布说明。
- 保留原 tag 和发布说明，不删除历史证据。
