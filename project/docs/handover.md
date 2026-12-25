# 交接包

- 采集：由现有 discovery 与能力执行，入口为 Web/`POST /api/v1/discoveries`；handover 不重复实现采集。
- 导出：`ops-platform handover export -db data/ops-platform.db -schema core/internal/store/schema/001_init.sql -out handover.zip`。
- 校验：`ops-platform handover verify -in handover.zip`，在干净内存库导入对象与关系并核对计数、校验和。
- 包内容：`handover.json`、`objects.json`、`relations.json`、`artifacts.json`、`artifacts/<id>`。
- 安全：对象 labels 中 password/token/secret/credential/private_key/access_key/api_key 会被剔除；导出写审计。
- 限制：artifact 导出取最近 100 条执行；缺失文件的 artifact 只保留元数据并标记 `stored: false`。
