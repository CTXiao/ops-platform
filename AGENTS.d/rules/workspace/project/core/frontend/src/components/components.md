<!--
status: active
owner: lead
scope: workspace/project/core/frontend/src/components
enforced_by: review
updated: 2026-12-22
-->
# components

- 提供 slot host、片段加载、错误边界与回退；片段失败不得白屏。
- 图/树/表/时间线原语归 core；模块只声明 visual，不自带布局。
- 对象地图默认聚焦 + 一跳；超限聚合，禁止全量关系图。
- 组件 props 只接收已解析数据与回调，不直接 fetch。
- 所有组件使用 `@/ui` 与全局 token，不写模块级全局样式。
