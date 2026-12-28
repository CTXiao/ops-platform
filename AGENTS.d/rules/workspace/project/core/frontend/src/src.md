<!--
status: active
owner: lead
scope: workspace/project/core/frontend/src
enforced_by: review
updated: 2026-12-27
confirmed_by: human
-->
# src

- 唯一壳：`core/frontend` 拥有布局、路由、状态、主题；模块只提供 `ui.yaml` 片段。
- 页面只调用 `lib/api.ts`，禁止在组件里散落 fetch。
- 顶层视图固定：`command`（指挥台）、`platform`（平台能力，子页 `functions / orchestrations / registry`）；项目工作区视图：`objects`、`actions`、`patrol`、`access`、`executions`。旧 URL `view=home` 归一到指挥台，`view=map` 归一到对象地图，旧 `view=functions / flows / registry` 归一到平台能力对应子页。
- 全局壳层：`TopBar` 只放品牌、三个一级入口与全局操作；`SideNav` 在所有视图常显作为二级菜单，顶部 `#project` 为当前项目选择器，下方工作区导航经 `openWorkspaceView` 从任意视图进入/切换并加载所选项目数据；`loadProjects` 后若无有效 `selectedProjectId` 需解析显示项目（URL→上次使用→首个）但不改变 `commandProjectId`；对象搜索只在对象清单工具条。
- 凭据类型只消费后端 `/access/catalog` 的 `title` 短名，不附加 id 或本地映射；凭据无名称输入/显示，API 与类型定义不含 name；接入迁移包只通过 `lib/api.ts` 调后端 exports/imports，前端不拼包/解包/加解密/本地存储口令或凭据。
- 页面级标题统一使用 `PageHeader`（单行 40px），标题取页面名（接维详情为当前项目名）；平台能力三子页签由 `PlatformView` 放在同一页头右侧作为紧凑切换条，`FunctionCatalog`/`OrchestrationView`/`RegistryView` 只交付内容与工具条，不再输出页面级页头。
- 顶栏一级入口固定为“指挥台”“项目工作区”“平台能力”；“项目工作区”点击按 URL `project` → 上次使用项目 → 项目列表第一个解析有效项目，进入 `objects` 并写入 URL `project`；无项目时入口禁用并提示先在指挥台新建项目。上次使用项目只保存项目 ID，不保存凭据或项目数据。
- `state.selectedProjectId` 是工作区唯一项目上下文并写入 URL `project`；指挥台独立持有当前接维项目 `commandProjectId`（URL `command_project`），不得默认取 `projects[0]`。切换项目必须重新读取该项目的对象、执行与落地数据。
- 工作区数据请求必须带 `project_id`；API 客户端集中附加并校验，不在组件拼接项目过滤。
- 对象详情必须同时展示关联与时间线，缺一不可。
- artifact 只按 id 与 `project_id` 下载，不得拼接文件路径。
- 组件库只允许经 `@/ui` 包装层引用；禁止直接 import。
- 模块片段只能通过 slot 注册表挂载；不得新增模块路由、壳或全局样式。
- 命名以 `../glossary.md` 为准；禁止同义词漂移。
- 不引入第二套导航或重复数据源。
- 注册表必须平铺展示对象类型、关系、模块、功能、编排五类声明，并支持搜索与交叉跳转；不允许只展示前三类。
- 功能目录显示声明分类/顺序/适用对象/受众/模块/输入输出/被编排引用，支持搜索与声明属性筛选；不得维护 `categoryTitles` 等本地映射。
- 编排画布标明“节点=功能、箭头=数据依赖、分组仅展示”，支持按声明的 `category/category_title/category_order` 筛选与分组排序；平台能力页只展示定义与场景，运行入口按 `action_scope` 投影到指挥台或项目内作业。
- 注册表功能/编排/对象类型表直接展示 API 返回的 `category_title` 与声明属性，禁止本地翻译表。
- 术语固定：功能独立可调用；编排固定 DAG；执行是运行记录；能力是内部 handler。
- 对象分类、类型显示名与匹配信号来自 API 声明；前端不得维护对象分类表；工作区对象只含当前项目非 `configuration` 对象。
- 指挥台只读 store 的真实项目、落地覆盖、候选、证据、配置计数与执行数据，按真实状态给出下一步；不得维护假阶段或百分比；不得以 `projects[0]` 代替用户选择。
- 项目内作业与指挥台接维动作只使用 `GET /projects/{id}/actions` 的服务端声明投影结果；不得按 workflow/category ID 或本地对象集合猜测归位。
- 工作区加载与项目切换必须同时刷新当前项目的 landing、候选与动作投影；直接打开巡检等 URL 不得复用上一项目候选。
