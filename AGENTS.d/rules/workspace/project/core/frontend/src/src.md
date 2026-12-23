<!--
status: active
owner: lead
scope: workspace/project/core/frontend/src
enforced_by: review
updated: 2026-12-23
-->
# src

- 页面只调用 `lib/api.ts`，禁止在组件里散落 fetch。
- 四个页签固定为执行、对象、注册表、发现；新增页签先改规则。
- 对象详情必须同时展示关联与时间线，缺一不可。
- artifact 只按 id 下载，不得拼接文件路径。
- 不引入组件库；样式集中在 `styles.css`。
