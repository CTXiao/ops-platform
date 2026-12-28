<!--
status: active
owner: lead
scope: workspace/project/core/api
enforced_by: review
updated: 2026-12-28
confirmed_by: human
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
- 编排运行：`POST /api/v1/orchestrations/{id}/runs` 接收 `input`、`confirm` 与必填 `project_id`；按 DAG 执行功能节点，返回 `{id,status,steps}`；confirm 节点未确认时返回失败结果；legacy capability 步骤同样在带 `project_id` 的子执行中运行。
- 执行归属：运行功能、编排、通用执行与发现时请求必须带已存在项目的 `project_id`；功能运行、执行创建、发现执行、编排的 capability 子执行与落地活动记录全部关联该项目。仅项目创建本身可从无项目上下文发起并立即形成新项目。
- 项目作用域读取：`GET /objects`、`GET /objects/{id}`、时间线、执行列表/详情/事件/证据与关系写入必须携带 `project_id`（查询参数或请求体）；服务端按项目校验并过滤，跨项目返回 `project.not_found` 或稳定拒绝码，不得只靠前端过滤。项目内对象响应含 `project_id`。
- 项目组合：`GET /projects` 返回 `items` 与 `next_cursor`，每项含项目真实接维状态、证据/候选/确认计数；`POST /projects` 创建项目并返回 `{project, ...summary}`，建项目不要求预先选择对象类型、厂商或中间件。
- 项目接维：`GET /projects/{id}/landing` 返回真实接维概览：配置计数、证据/候选/未匹配/已确认/已驳回计数、逐对象类型落地域（已落地待基线确认、已确认、过期、漂移、缺失）与总状态；待确认与未匹配不得折算为完成。
- 动作投影：`GET /projects/{id}/actions` 按服务端校验返回 `onboarding_ids` 与 `project_ids`；onboarding 动作来自 `action_scope=onboarding`，project 动作还必须在当前项目存在适用 `subject_types` 对象；运行编排时同一校验必须再次执行。
- 观测与匹配：`GET/POST /projects/{id}/evidence` 读写该项目观测证据（address、source、signals、facts、observed_at）；`POST /projects/{id}/refreshes` 新建一次重新匹配并返回执行体与最新概览，依据全部启用模块/子模块/孙模块对象类型声明的 `match.signals` 匹配，保留既有确认；`GET /projects/{id}/candidates` 返回候选（含状态与当前落地状态）；`PATCH /candidates/{id}` 接收 `status=confirmed|rejected` 与可选 `object_type`，仅能从匹配结果确认；确认时幂等写入该项目资源对象。
- 落地活动：登记观测证据、重新匹配、确认/驳回候选均写入该项目关联的已完成执行记录；执行类型分别使用 `landing_collect`、`landing_refresh`、`landing_confirm`，不得产生无项目业务执行。
- 平台只读：功能、编排定义与注册表属于平台契约，不带项目数据；实际运行必须按上条落到明确项目。
- 项目配置导出：`POST /api/v1/projects/{id}/exports` 接收 `{passphrase}`（至少 8 字符，不入路径/查询/日志），后端返回 `application/vnd.ops-platform.project-transfer+json` 附件；只包含项目基本信息、手工凭据（含受保护密文字段）、网段与显式绑定，自动发现凭据/对象/证据/执行/artifact 不入包；包内敏感内容以口令派生密钥 AEAD 认证加密，不含明文凭据。
- 项目配置导入：`POST /api/v1/projects/imports` multipart（`file`、`passphrase`、可选 `overwrite=true`）；默认检测项目身份冲突返回 409 `project.conflict` 与冲突报告且不写库；仅 `overwrite=true` 时在同一项目 ID 内事务原子替换项目基本信息、全部网段与手工凭据，移除自动发现凭据，其他对象/证据/执行记录不变；格式/口令/字段/类型/网段/绑定校验失败返回 422 `project.transfer_invalid` 且零写入；导出/导入/覆盖写不含口令/密钥/密文/明文的审计。
