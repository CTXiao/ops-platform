<!--
status: active
owner: lead
scope: workspace/project/core/frontend/src/components
enforced_by: review
updated: 2026-12-26
confirmed_by: human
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
- `CommandCenter` 是项目之外的独立页面：首层项目组合与新建项目，进入项目后为接维视图：接入配置、证据登记、匹配候选/未匹配、确认、逐域落地覆盖、更新缺口、一次性接入运行和项目执行记录；不嵌入工作区对象明细或日常项目作业，不渲染假阶段/零值填充卡片。
- 指挥台接入配置由单一 `AccessConfigPanel` 承载：凭据多行编辑与显式范围绑定、四类网段批量粘贴与后端规范化预览、计划预览和一次启动；不得恢复逐条凭据/目标表单或逐条 onboarding 动作卡片。
- `OnboardingRunStatus` 只消费一个根 Execution 的 `TaskProgress` 数据，显示目标级失败与重跑入口；计划来源、凭据类型、范围类别全部取后端接口，不在组件内建枚举。
- CommandCenter 单项目详情固定采用五个页内分页：凭据、网段、接入运行、发现与确认、覆盖与记录；同一时刻只展示当前分页面板，分页条使用 tab/tablist/tabpanel 语义，下一动作 CTA 必须直接切换到对应分页。
- AccessConfigPanel 按 `section` 只渲染当前段；已有凭据的范围绑定默认折叠为已选摘要，展开后才显示逐项复选框；折叠不得隐藏所选数量或已选范围摘要，也不得删除多行编辑、保存、删除或自动发现只读语义。
- 覆盖与活动在宽屏并排展示；指挥台分页条与所有面板在 1024px 宽度下不得产生页面级横向溢出。
- `TopBar` 一级入口固定为指挥台、平台能力；项目选择只在项目工作区显示并触发真实项目切换；`SideNav` 只在项目工作区显示，按数据/使用/项目内作业分组：对象、巡检、访问、作业、执行记录。
- 平台能力不在 `SideNav`，注册表/功能/编排均不混入项目导航。
- 组件 props 只接收已解析数据与回调，不直接 fetch；数据请求集中在 store 调用 API。
- 所有组件使用 `@/ui` 与全局 token，不写模块级全局样式。
