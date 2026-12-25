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
- 对象清单与地图由对象工作区切换；清单按声明对象类型分组与分类筛选，地图只画非配置对象的真实关系；无关系显示空状态而非孤点。
- 地图视角切换只重新聚焦同视角对象，不改变顶级视图。
- 功能目录为高密度主从：`catalog-list` 紧凑行 + `FunctionPanel` 声明属性/引用；平台页只读呈现声明与引用，不在平台直接运行。
- 编排页在平台模式下三栏只读：`catalog-list`、`OrchestrationCanvas`、`orchestration-side`，只展示定义、分组和场景；项目模式 `ProjectActionsView` 复用 `WorkflowRunPanel`，所有运行带当前项目。
- 功能/编排组件不得定义分类、受众、副作用或动作场景标题映射；排序只取声明。
- `CommandCenter` 是项目之外的独立页面：首层项目组合与新建项目，进入项目后为接维视图：配置准备、证据登记、匹配候选/未匹配、确认、逐域落地覆盖、更新缺口、声明投影的 onboarding 动作和项目执行记录；不嵌入工作区对象明细或日常项目作业，不渲染假阶段/零值填充卡片。
- 指挥台 onboarding 动作卡片由 `GET /projects/{id}/actions` 的声明结果生成，新增或修改 `action_scope: onboarding` 声明不得要求改组件。
- `TopBar` 一级入口固定为指挥台、平台能力；项目选择只在项目工作区显示并触发真实项目切换；`SideNav` 只在项目工作区显示，按数据/使用/项目内作业分组：对象、巡检、访问、作业、执行记录。
- 平台能力不在 `SideNav`，注册表/功能/编排均不混入项目导航。
- 组件 props 只接收已解析数据与回调，不直接 fetch；数据请求集中在 store 调用 API。
- 所有组件使用 `@/ui` 与全局 token，不写模块级全局样式。
