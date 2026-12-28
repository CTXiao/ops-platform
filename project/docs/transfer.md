# 项目配置导出导入

- 范围：项目基本信息、手工目标侧凭据（含受保护的密文字段）、网段与显式绑定；不包含自动发现凭据、对象/关系、证据、候选、基线、执行记录与 artifact。
- 导出：`POST /api/v1/projects/{id}/exports`，请求体 `{"passphrase":"..."}`（至少 8 字符），返回 `.opsproj` 加密迁移包；方案 A：口令派生 + AES-256-GCM，包内无明文凭据。
- 导入：`POST /api/v1/projects/imports`，multipart 字段 `file`（迁移包）、`passphrase`、可选 `overwrite=true`。默认新建项目；若项目身份已存在，返回 `409 project.conflict` 与冲突报告且不写库；人类确认后以 `overwrite=true` 原子覆写同项目 ID 下的项目基本信息、网段与手工凭据（冲突报告明确将移除自动发现凭据，其他对象/证据/执行记录保留）。
- 校验失败返回 `422 project.transfer_invalid`（格式/口令/类型/字段/网段/绑定/大小）；全程事务，无半成品。导出/导入/覆写写不含口令、密钥、密文、明文凭据的审计。
- 凭据导入后在目标实例以本机主密钥重新加密；导出侧只导出手工凭据，前端只在指挥台提供导出/导入对话框与冲突确认，不生成/解析/加解密迁移包。
- 相关契约：`core/api/transfer`、`core/api/access/transfer.go`、`core/api/transfer_handlers.go`、`core/internal/store/transfer.go`；手册 `run.md`。
