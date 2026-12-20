<!--
status: active
owner: lead
scope: workspace/git
enforced_by: review
updated: 2026-12-20
-->
# Git 命名

- 提交信息：`<type>(<scope>): <summary>`；type 取 `docs|feat|fix|chore|release`。
- scope 用 module/feature ID 或目录名；summary 用中文或英文单句，不加句号。
- 示例：`docs(agents): split naming rules out of AGENTS`。
- tag：`v<MAJOR>.<MINOR>.<PATCH>`，annotated；版本只用于 tag 与发布说明。
- 归档/迁移提交在 summary 中写明源与目标目录。
