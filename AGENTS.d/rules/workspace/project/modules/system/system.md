<!--
status: active
owner: lead
scope: workspace/project/modules/system
enforced_by: review
updated: 2026-12-24
-->
# system 模块

- 声明平台级功能：项目/凭据/目标/预检、基线评估/确认/查询、对象查询、API/规则/事件清单。
- 凭据对象只保存 secret 引用，禁止明文；基线对象按 object_id 幂等。
- 核心功能 handler 由 core/api 注册，模块不实现业务逻辑。
