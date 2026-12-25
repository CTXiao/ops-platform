<!--
status: active
owner: lead
scope: workspace/project/core/api
enforced_by: review
updated: 2026-12-25
-->
# RESTful 接口

- 路径必须是 `/api/v1/<资源复数>`；资源用名词，禁止 `getXxx`、`doXxx`、`createXxx` 之类动词段。
- 动作由 HTTP 方法表达：`GET` 读、`POST` 创建、`PUT`/`PATCH` 整体或部分更新、`DELETE` 删除；禁止用 `GET` 改状态。
- 子资源只嵌套一层：`/executions/{id}/events`；禁止三层以上嵌套，跨资源关系用查询参数。
- 对象只读接口：`GET /objects` 支持 `type`、`limit`、`cursor`，返回 `items` 与 `next_cursor`；`GET /objects/{id}` 返回对象与其关联，未知对象返回 `object.not_found`。
- 对象写入接口：`POST /objects` 以 `object_type` 与 `identity_key` 幂等写入；类型未声明返回 `object.type_unknown`，身份为空返回 400。
- 证据接口：`GET /executions/{id}/artifacts` 返回该执行的 artifact 列表；`GET /artifacts/{id}` 按 id 下载文件，未知 id 返回 `artifact.not_found`。
- 注册表只读接口：`GET /object-types` 返回含 `category/category_title/category_order` 的声明；`GET /relations` 返回关系声明；均按名称排序，不返回裸数组。
- 时间线接口：`GET /objects/{id}/timeline` 返回该对象的事件流，按时间升序；未知对象返回 `object.not_found`。
- 发现入口：`POST /discoveries` 接收 `scenario` 与 `input`，按声明顺序生成 stage 并执行；未知场景返回 `discovery.unknown_scenario`。
- 执行历史：`GET /executions` 按创建时间倒序返回最近执行，默认 50、上限 100，返回 `items` 与 `next_cursor`。
- 关系写入：`POST /associations` 接收 `source_id`、`target_id`、`kind`，经注册表校验后写入；未登记返回 `association.invalid`。
- 集合 `GET` 必须支持分页参数 `limit`、`cursor`，返回 `items` 与 `next_cursor`；不返回裸数组。
- 创建成功返回 `201` 与资源体；异步创建返回 `202` 与资源体，资源体必须含 `id` 与 `status`。
- 更新返回 `200` 与资源体；删除成功返回 `204` 无体。
- 错误统一 `{"error": "<可读信息>", "code": "<稳定码>"}`；`code` 不复用可变文案，命名与首批清单见 `errors/errors.md`。
- 状态码只允许 `200/201/202/204/400/401/403/404/409/422/500/503`；禁止用 `200` 包裹错误。
- 幂等创建必须由客户端提供幂等键或由服务端按自然键去重；重复请求返回同一资源 ID。
- 流式进度用 `GET /<资源>/{id}/events` 的 SSE；断线由客户端重连并回读资源。
- 时间一律 RFC3339 UTC；ID 不暴露自增序号。
- 凭据、token、密码禁止出现在路径与查询串。
- `core/api` 不得导入 `core/internal/**`；需要存储能力时在 api 内定义只读接口。
- 模块接口：`GET /api/v1/modules` 返回已启用模块的 id、type、parent、children、entries，按 id 排序；未启用不返回。
- 工作流接口：`GET /api/v1/workflows` 返回已注册编排的 id、title、inputs、steps，按 id 排序；未启用不返回。
- 两者返回 `items`，不返回裸数组；不得包含凭据或命令明文。
- 功能接口：`GET /api/v1/functions` 返回已启用模块声明的功能描述（含 category/category_title/category_order/subject_types/audience/inputs/outputs/handler/side_effect/mode/module_id），按 id 排序。
- 编排接口：`GET /api/v1/orchestrations` 返回已启用编排的 id/title/description/category/category_title/category_order/subject_types/module/inputs/steps/outputs，步骤含 function 或 capability、group、inputs 映射；按 id 排序。
- 功能与编排接口同样返回 `items` 与 `next_cursor`，支持 `limit/cursor`。
- 功能运行：`POST /api/v1/functions/{id}/runs` 接收 `input` 与可选 `target_object`；capability 功能返回 201 执行体，core 功能返回 200 `{id,status,output}`。
- 编排运行：`POST /api/v1/orchestrations/{id}/runs` 接收 `input` 与 `confirm`；按 DAG 执行功能节点，返回 `{id,status,steps}`；confirm 节点未确认时返回失败结果。
