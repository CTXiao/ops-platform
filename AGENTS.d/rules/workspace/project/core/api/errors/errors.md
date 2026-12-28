<!--
status: active
owner: lead
scope: workspace/project/core/api/errors
enforced_by: review
updated: 2026-12-28
-->
# API 错误码

- 错误码格式固定 `<namespace>.<reason>`，命名空间为 `api`、`auth`、`capability`、`execution`、`trace`、`project`、`access`、`object`、`artifact`、`candidate`、`function`、`association`、`discovery` 等已登记前缀。
- 错误码一旦发布不得修改语义；新增只追加，不复用旧码。
- 同一个码只能映射一个 HTTP 状态码；映射表在 `core/api/errors`。
- 错误体固定 `{error, code}`；`error` 是可读信息，`code` 是稳定标识。
- 首批码：`api.invalid_body`、`api.stream_unsupported`、`api.internal`、`auth.unauthenticated`、`auth.forbidden`、`capability.unknown`、`capability.not_enabled`、`execution.not_found`、`trace.not_found`、`trace.disabled`。
- 禁止用 `200` 包裹错误，禁止只返回文本不带 `code`。
- 项目迁移：`project.conflict`（409，项目身份已存在，冲突报告随错误体返回且默认不写库）、`project.transfer_invalid`（422，迁移包/口令/字段/网段/绑定校验失败）；导入/覆盖失败不得半写入。
