<!--
status: active
owner: lead
scope: workspace/project/core/api/capabilities
enforced_by: review
updated: 2026-12-22
-->
# capabilities

- `Deps` 只注入平台服务：`Storage` 与 `Modules`；模块不得反向导入 `core/internal`。
- 采集类能力由模块注册 `core/api/recipe` 的处理器，命令与解析不得写回 backend。
- 能力注册失败必须返回错误；禁止降级为跳过或空处理器。
- 能力 ID 与配方的 `emit.object_type` 归属保持单一：一个能力只产出一类对象。
