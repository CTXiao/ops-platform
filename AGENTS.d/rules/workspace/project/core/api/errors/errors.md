<!--
status: active
owner: lead
scope: workspace/project/core/api/errors
enforced_by: review
updated: 2026-12-23
-->
# API 错误码

- 错误码格式固定 `<namespace>.<reason>`，命名空间为 `api`、`auth`、`capability`、`execution`、`trace`。
- 错误码一旦发布不得修改语义；新增只追加，不复用旧码。
- 同一个码只能映射一个 HTTP 状态码；映射表在 `core/api/errors`。
- 错误体固定 `{error, code}`；`error` 是可读信息，`code` 是稳定标识。
- 首批码：`api.invalid_body`、`api.stream_unsupported`、`api.internal`、`auth.unauthenticated`、`auth.forbidden`、`capability.unknown`、`capability.not_enabled`、`execution.not_found`、`trace.not_found`、`trace.disabled`。
- 禁止用 `200` 包裹错误，禁止只返回文本不带 `code`。
