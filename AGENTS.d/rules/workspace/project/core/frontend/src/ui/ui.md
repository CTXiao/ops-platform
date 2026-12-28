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
- 共享页头 `PageHeader` 是唯一页面级标题组件，单行 40px，使用 `--page-header-height`、标题字号、间距等令牌；只含标题、可选返回与右侧操作插槽，不写眉题或介绍段。
- `UiEmpty` 只接收 title 与操作插槽，不接收/不渲染 description；`UiPanel` hint 只放数据计数或单位，不放说明文案。弹层遮罩等共享视觉令牌（如 `--overlay-scrim`）只在 tokens.css 定义。
- 颜色令牌提供 Light/Dark 两套值，根元素 `color-scheme: light dark`，Dark 通过 `@media (prefers-color-scheme: dark)` 在 `tokens.css` 内覆盖；组件只消费语义令牌，不写主题分支、不含手动主题切换。
