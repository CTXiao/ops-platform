<!--
status: active
owner: lead
scope: workspace/document
enforced_by: review
updated: 2026-12-20
-->
# 归档与替代

- 规则废弃：标 `archived` 并写 `superseded_by`，或移入该 scope 的 `_archive/`；不删除。
- 被替代的活跃文档：`superseded_by: <新路径>` + `status: archived`。
- 归档前确认引用已清理；同次搜索验证无残留。
- 归档文件保留原名；不复用已归档文件名。
- 历史由 Git 保存，不维护独立 history 文件。
- 同一任务内清理：旧路径引用、空目录、失效链接、临时文件。
- 改路径必须同次全局替换，并搜索验证。
- 需求卡归档见 `../requirement/archive.md`；规则 scope 的 `_archive/` 按需创建。
