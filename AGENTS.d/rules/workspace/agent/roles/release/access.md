<!--
status: active
owner: lead
scope: workspace/agent/roles/release
enforced_by: review
updated: 2026-12-20
-->
# release 权限

- 可写：`AGENTS.d/requirements/release_<topic>.md`、`outputs/output_agent/release/`。
- `project/` 只读；需要改版本号、构建配置、发布脚本时，交 dev 执行。
- 唯一执行状态冻结和打 tag 的帽。
- 额外禁止移动或删除已有 tag。
- 不把 `outputs/` 中间产物、缓存、日志打进发布 commit。
- 不在冻结后修改已 tag 的文件；不覆盖他人发布。
- 不未经 human 确认删除 tag、强制推送、改写发布历史。
