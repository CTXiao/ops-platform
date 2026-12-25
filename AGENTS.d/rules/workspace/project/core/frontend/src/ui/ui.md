<!--
status: active
owner: lead
scope: workspace/project/core/frontend/src/ui
enforced_by: review
updated: 2026-12-23
-->
# ui

- 本层是组件库或原生控件的唯一包装层；模块不得直接依赖第三方组件库。
- 当前首版零第三方依赖，统一用 `UiButton`、`UiStatus`、`UiPanel`、`UiEmpty` 与 `styles.css` token。
- 颜色、间距、字号、状态色只允许在 `styles.css` 定义；组件不写模块级全局样式。
- 新增包装组件必须保持可键盘操作、可聚焦、有可见标签。
