<!--
status: active
owner: lead
scope: workspace/project/core/frontend/src/components
enforced_by: review
updated: 2026-12-25
-->
# components

- 提供 slot host、片段加载、错误边界与回退；片段失败不得白屏。
- 图/树/表/时间线原语归 core；模块只声明 visual，不自带布局。
- 对象地图默认聚焦 + 一跳；超限聚合，禁止全量关系图。
- 对象清单与地图由对象工作区切换；清单按声明对象分类筛选、按类型分组，地图只画非配置对象的真实关系；无关系显示空状态而非孤点。
- 地图视角切换只重新聚焦同视角对象，不改变顶级视图。
- 功能目录为高密度主从：`catalog-list` 紧凑行 + `FunctionPanel` 声明属性/引用/两列运行表单；筛选只读 API 声明属性。
- 编排页三栏：`catalog-list`、`OrchestrationCanvas`、`orchestration-side`；右栏在节点详情与 `WorkflowRunPanel` 间切换，不直接 fetch。
- 功能/编排组件不得定义分类、受众或副作用标题映射；分组的顺序只取 `category_order`。
- `CommandCenter` 是指挥台独立页面：头部状态、下一步主操作、准备度清单、按声明分组的编排卡片、最近执行与声明摘要；不渲染 S1/S2/S3 步骤条，不用零值填满卡片。
- `TopBar` 的指挥台按钮是一级入口，`SideNav` 只在项目工作区显示并固定作业/资产/工具/资料四组；对象检查器只在对象工作区显示。
- 指挥台卡片只做上下文跳转（编排页/功能页/对象清单/执行页/注册表），不在页面内嵌运行表单或复制明细列表。
- 组件 props 只接收已解析数据与回调，不直接 fetch。
- 所有组件使用 `@/ui` 与全局 token，不写模块级全局样式。
