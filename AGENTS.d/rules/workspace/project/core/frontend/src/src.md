<!--
status: active
owner: lead
scope: workspace/project/core/frontend/src
enforced_by: review
updated: 2026-12-23
-->
# src

- 唯一壳：`core/frontend` 拥有布局、路由、状态、主题；模块只提供 `ui.yaml` 片段。
- 页面只调用 `lib/api.ts`，禁止在组件里散落 fetch。
- 路由至少包含：阶段首页、对象地图、对象详情、编排、执行、注册表。
- 对象详情必须同时展示关联与时间线，缺一不可。
- artifact 只按 id 下载，不得拼接文件路径。
- 组件库只允许经 `@/ui` 包装层引用；禁止直接 import。
- 模块片段只能通过 slot 注册表挂载；不得新增模块路由、壳或全局样式。
- 命名以 `../glossary.md` 为准；禁止同义词漂移。
- 不引入第二套导航或重复数据源。
