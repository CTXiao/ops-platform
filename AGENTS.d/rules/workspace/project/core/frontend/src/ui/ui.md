<!--
status: active
owner: lead
scope: workspace/project/core/frontend/src/ui
enforced_by: review
updated: 2026-12-27
confirmed_by: human
-->
# ui

- 本层是组件库或原生控件的唯一包装层；模块不得直接依赖第三方组件库。
- 当前首版零第三方依赖，统一用 `UiButton`、`UiStatus`、`UiPanel`、`UiEmpty` 与 `tokens.css` 全局令牌。
- 颜色、间距、字号、圆角、状态色和壳层尺寸只在 `tokens.css` 定义；`styles.css` 与组件 scoped 样式只消费 `var(--*)` 令牌，禁止写字面色、零散间距、字号或圆角；组件不写模块级全局样式。
- 新增包装组件必须保持可键盘操作、可聚焦、有可见标签。
