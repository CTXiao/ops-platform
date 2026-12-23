<!--
status: active
owner: lead
scope: workspace/project/modules
enforced_by: review
updated: 2026-12-23
-->
# 模块 docs

- 模块 `docs/` 可选；只写不可从 `module.json`、`frontend/ui.yaml`、rules 推导的人读内容。
- 允许：操作限制、厂商/版本特例、典型示例、设计取舍。
- 禁止：复述 manifest 字段、UI 字段、规则正文；一行式占位；UI 规格。
- 没有内容不建 `docs/`；删除目录时同步删除规则镜像占位。
