<!--
status: active
owner: lead
scope: workspace/project/core/frontend/src/lib
enforced_by: review
updated: 2026-12-22
-->
# lib

- `api.ts` 是唯一 HTTP 入口；类型与响应形状集中定义。
- 使用 normalized store：对象、关系、执行、事件按 id 索引；视图只读选择器。
- 选中是全局单例；URL 承载 scope、视角、选中、过滤、时间。
- SSE 事件批量入 store；断线降级轮询；不得本地估算状态。
- 不在组件内复制服务端状态或另建缓存。
