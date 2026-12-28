<!--
status: done
owner: dev
batch: B59
labels: frontend,layout,navigation,shell
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-28
depends: 107
thread: 105
scope: project/core,project/modules,project/docs,AGENTS.d/rules/workspace/project
source: human 2026-12-28：凭据单行/去名称/类型短名、全局侧边栏与项目选择器、全局不展示说明类信息及项目配置导出导入讨论确认
design: —
-->

# 全局左侧边栏与项目选择器归位

## 时间线

### R1 · 2026-12-28 09:35 · human

**原始表达（逐字）**

> # 需求讨论：
> 前端凭据
> - 凭据不用名称
> - 凭据添加的占用空间太多了，最好一次只有一行
> - 凭据的类型，名字太长了，简介点（要从底层拿的数据，唯一、统一、一致性，别前端自定义）
> 前端布局
> - 项目工作区的左侧边栏是不是可以统一到其他页面？
> - 项目工作去的”当前项目+下拉框“导致header不一致，换到侧边栏里面
> 前端全局
> - 注释、备注、补充、说明、ai记录等等 信息，别展示

**归纳**

- 背景：当前凭据表单含名称、占用空间大，类型名称较长；项目工作区侧边栏/项目选择器造成页头不一致；页面仍有说明类信息展示。
- 目的：精简凭据输入与类型名称、统一全局壳层和二级导航、减少非业务信息噪音。
- 要求：凭据不用名称、每条凭据一行、类型名称简洁且来自底层统一数据；侧边栏统一到其他页面并将当前项目选择器移入侧边栏；不展示注释/备注/补充/说明/AI记录等信息。
- 约束：类型名称不得由前端自定义。

**AI 分析**

```json
{
  "basis": [
    "R1：凭据去名称、单行、类型短名后端来源；全局侧边栏与项目选择器移入侧边栏；不展示说明类信息。",
    "project/core/frontend/src/components/AccessConfigPanel.vue:203-249 目前是凭据列表+独立编辑区，含名称输入、类型标题（id）后缀、来源说明、多行字段与范围折叠。",
    "project/core/api/access/service.go:196-199、429 要求 name；project/core/internal/store/access.go:113-119 按项目保证 name 唯一；onboarding.go 使用 credential.Name。",
    "project/modules/**/module.json 声明 8 个凭据类型，其中 virt_readonly、openstack_readonly、k8s_kubeconfig_readonly 标题较长；access_registry.go:96-115 聚合时未校验全局唯一。",
    "project/core/frontend/src/App.vue 只在工作区分支渲染 SideNav；TopBar.vue:40-46 只在工作区显示当前项目下拉框，平台显示 scope-mode；Command/Patform 无侧边栏。",
    "前端多个组件仍有 .ui-hint、UiEmpty description、next-action summary、功能/编排/作业 description、巡检 hint、画布 legend 等说明文案；当前未发现独立 AI 记录字段。"
  ],
  "judgement": [
    "事实：凭据名称与类型标题都涉及后端/模块契约，必须全栈处理。",
    "事实：侧边栏目前只在工作区出现，项目选择器位于顶栏导致 header 结构与其它页面不一致。",
    "推断：应拆为凭据名称、类型短名、单行凭据、全局侧边栏、全局去说明、配置导出导入六张卡串行交付。"
  ],
  "impact": [
    "project/core/api/access、internal/store、platform modules manifests 与 core/frontend 凭据/壳层/文案组件",
    "前端设计、组件、任务、UI、术语规则与需求归档"
  ],
  "open": [
    "凭据名称是否彻底删除字段",
    "类型短名清单",
    "一次一行的具体含义",
    "侧边栏一级菜单归属",
    "说明文案例外范围"
  ]
}
```

### R2 · 2026-12-28 09:46 · human

**原始表达（逐字）**

> 补充：
> - 需要项目、凭据、网段 信息导出导入的功能。（不能是前端独立的，要符合整个项目要求）

**归纳**

- 背景：需要项目、凭据、网段信息的导出导入。
- 目的：让项目配置可迁移/复用，并符合整个项目架构与安全要求。
- 要求：提供项目、凭据、网段导出导入；不能做成前端独立功能，必须由后端与项目模型统一承载。
- 约束：符合整个项目要求。

**AI 分析**

```json
{
  "basis": [
    "R2：要求项目、凭据、网段信息导出导入，不能是前端独立功能。",
    "project/core/handover.go：现有 CLI handover export 只导出 objects/relations/artifacts 与校验清单；handover verify 只写入内存库，不包含项目基本信息、凭据、网段、绑定，也不提供真实导入。",
    "project/core/api/router.go：已有项目创建与 access 范围/凭据 API；项目创建在 landing_handlers.go:333 createProject，access 在 service/store 中维护。",
    "project/modules/**/module.json 中 credential_types 与字段声明是凭据字段校验唯一来源；access_credential 密文由平台主密钥加密，不可直接跨实例读取。"
  ],
  "judgement": [
    "事实：导出导入必须是版本化后端迁移包与后端 API，而不是前端拼 JSON。",
    "事实：包含凭据密钥时必须使用口令加密迁移包并在目标实例重新加密落库；仍可复用现有 handover 的 schema_version/校验思想，但不能假装现有 handover 已支持。",
    "推断：新增全栈卡片 110，放在凭据模型/短名和全局壳层/说明规则之后。"
  ],
  "impact": [
    "project/core/api 新导入导出接口与迁移包契约、access/service/store 凭据加解密与事务、模块类型/字段校验",
    "指挥台项目入口 UI、审计/执行记录、项目文档与前端/API 规则"
  ],
  "open": [
    "密钥方案 A/B",
    "冲突覆盖策略",
    "导出范围与是否包含发现凭据"
  ]
}
```

### R3 · 2026-12-28 10:06 · human

**原始表达（逐字）**

> # 补充：
> 方案 A（推荐，含凭据密钥）
> 1、报告冲突，人类确认是否覆盖
> 2、暂时只做“项目基本信息 + 手工凭据 + 网段/绑定”，
> 口径：
> 1、后端内部保留自动生成唯一标识
> 2、嗯。
> 3、每条占一行
> 4、header是一级菜单（常显），侧边栏是二级菜单，独立于一级菜单内
> 5、保留

**归纳**

- 背景：lead 已给出凭据、布局、说明文案与导出导入方案及待确认项。
- 目的：确认六项需求的口径与安全策略。
- 要求：导出导入选 A（含凭据密钥口令加密包）；冲突先报告、人类确认后覆盖；只做项目基本信息+手工凭据+网段/绑定；后端内部自动生成唯一标识；接受类型短名；每条凭据一行；header 作为一级菜单常显，侧边栏作为二级菜单；保留错误/告警、确认/高危、输入格式约束。
- 约束：方案 A 不得明文暴露凭据；导出仅手工凭据、网段/绑定与项目基本信息。

**AI 分析**

```json
{
  "basis": [
    "R3 逐项确认：方案 A 加密包；冲突报告+人工确认覆盖；范围仅项目基本信息+手工凭据+网段/绑定；后端保留自动生成唯一标识；接受短类型名；每条凭据一行；header 一级菜单常显、sidebar 二级菜单；第 5 点保留错误/告警、确认/高危、输入格式约束。"
  ],
  "judgement": [
    "事实：105–110 的设计口径已全部确认，可进入立卡与实现。",
    "推断：覆盖已有项目时需在冲突报告中列出将被替换/删除的配置（包括未导出的自动发现凭据），由人类确认；导入需事务原子性。"
  ],
  "impact": [
    "新增 B59 需求卡 105–110",
    "前端/后端/模块/规则实现与验证、独立评审、归档、提交"
  ],
  "open": []
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：项目工作区左侧边栏是否可以统一到其他页面；当前项目+下拉框导致 header 不一致，应移到侧边栏；R3：header 是一级菜单（常显），侧边栏是二级菜单，独立于一级菜单内。",
    "App.vue:34-59 目前只在工作区渲染 app-body/SideNav，指挥台与平台能力走独立 main；TopBar.vue:40-46 仅工作区显示 #project，platform 显示 scope-mode，command 不显示。",
    "规则 099-104 仍规定侧栏只在项目工作区出现；需同步更新设计/组件/UI 规则。"
  ],
  "purpose": [
    "统一全站壳层：顶栏只承担始终可见的一级菜单与全局动作，左侧边栏作为二级菜单在所有页面常显；项目选择器归位侧边栏，消除页头结构差异。"
  ],
  "goals": [
    "AppShell 改为：固定顶栏 + 常显左侧边栏（184px 令牌）+ 主内容区 + 仅对象工作区需要的检查器；指挥台、平台能力、项目工作区都使用同一个 app-body 壳与侧边栏。",
    "TopBar 保持一致：品牌 + “指挥台 / 项目工作区 / 平台能力”三个一级入口 + 刷新/运行状态等全局动作；移除“当前项目+下拉框”和“平台定义·不分项目”，对象搜索移入对象清单内容工具条（不占 header）。",
    "SideNav 顶部放当前项目选择器（label+select，切换真实项目上下文、持久化最近项目；无项目时禁用并提示），下方是工作区二级导航（数据/使用/项目内作业：对象/巡检/访问/作业/执行记录）。",
    "侧边栏在所有页面点击二级项都能进入并加载所选项目的真实工作区视图：非工作区页面先进入工作区并重取数据；工作区内切换项目重取当前项目数据；指挥台 commandProjectId 不被侧栏项目切换污染。",
    "保持 1440/1024 下三栏工作台仍同排/主视图无页面级溢出；对象检查器仍只在对象工作区出现；记录与规则同步。"
  ],
  "non_goals": [
    "不把一级导航移入侧边栏（header 保持一级菜单）。",
    "不改变项目内业务视图/数据接口/权限边界；不增加新的项目或动作。",
    "不实现导出导入（110）与全局去说明（109）。"
  ],
  "hard_constraints": [
    "顶栏在所有页面只包含一致的一级菜单/品牌/全局动作，不含项目下拉框或页面特有说明；一级菜单三入口始终可在 1440/1024 使用。",
    "侧边栏全局常显并只作为二级菜单；项目选择器唯一位置在侧边栏；无项目时选择器与工作区导航禁用并给出可读提示。",
    "切换项目/从指挥台或平台进入工作区必须重取真实 project_id 数据，旧请求守卫保持有效；commandProjectId 与 selectedProjectId 隔离。",
    "固定 100dvh、顶栏 48px、侧栏 184px、内容内部滚动；加入全局侧栏后命令中心/平台在 1440×900 与 1024×900 仍无页面级横向或纵向溢出，三栏同排。"
  ],
  "acceptance": [
    "结构验收：1440/1024 下指挥台、平台能力、工作区五页 DOM 均存在同一 .topbar（三入口常显、无 #project/无 scope-mode）与同一 .sidenav（项目选择器+工作区二级导航）；对象检查器仅对象工作区出现。",
    "交互验收：在指挥台与平台能力点击侧栏巡检/访问/作业/执行记录/对象均进入当前项目真实工作区并加载对应数据；侧栏切换项目后工作区 URL/数据刷新且指挥台 command_project 不受影响；无项目时项目选择器/二级导航禁用提示可见。",
    "布局验收：1440×900 与 1024×900 全部页面 html 高度=视口、无页面级横向溢出、工作台三栏同排且主要操作可达；键盘可操作项目下拉/侧栏按钮；浏览器控制台错误为空。",
    "规则同步（design/components/src/ui/task）、npm build、go test ./...、go vet ./...、consistency.py、gate.py 通过；独立评审 PASS 无 blocker；保存 1440/1024 全页面截图与尺寸实测。"
  ],
  "execution_items": [
    {
      "title": "更新全局壳层、一级菜单与二级侧边栏规则",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "更新设计/组件/src/ui/任务规则：顶栏一级菜单常显且无项目选择器；SideNav 全局二级菜单含项目选择器与工作区导航；对象搜索归内容工具条；一致性通过。"
    },
    {
      "title": "重构 App 壳与侧边栏/顶栏布局",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "App.vue 所有页面使用常显 SideNav；TopBar 移除项目下拉和 scope-mode；SideNav 增加项目选择器并支持从任意页面进入工作区视图；search 移至对象工具栏；数据重取/隔离保持。"
    },
    {
      "title": "全局侧边栏浏览器与响应式回归",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "1440/1024 验证全部页面壳层结构、侧栏导航跨页进入、项目切换重取与指挥台隔离、无项目禁用、无溢出、三栏同排、控制台零错误；保存截图/指标。"
    },
    {
      "title": "全局侧边栏独立评审",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立评审核验一级/二级菜单职责、项目上下文隔离、响应式与回归，给出无 blocker 结论。"
    }
  ],
  "rounds": [
    {
      "id": "R1",
      "at": "2026-12-28 09:35",
      "actor": "human",
      "summary": "当前凭据表单含名称、占用空间大，类型名称较长；项目工作区侧边栏/项目选择器造成页头不一致；页面仍有说明类信息展示。"
    },
    {
      "id": "R2",
      "at": "2026-12-28 09:46",
      "actor": "human",
      "summary": "需要项目、凭据、网段信息的导出导入。"
    },
    {
      "id": "R3",
      "at": "2026-12-28 10:06",
      "actor": "human",
      "summary": "lead 已给出凭据、布局、说明文案与导出导入方案及待确认项。"
    }
  ],
  "rejected_options": [
    {
      "option": "把一级导航也移入左侧边栏",
      "why_rejected": "R3 明确 header 为一级菜单常显、侧边栏是二级菜单。"
    },
    {
      "option": "仅把项目下拉移到侧边栏但保留原只在工作区渲染侧栏",
      "why_rejected": "无法统一到其他页面，指挥台/平台仍没有二级菜单壳层。"
    }
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/project/core/frontend/design.md",
    "AGENTS.d/rules/workspace/project/core/frontend/src/components/components.md",
    "AGENTS.d/rules/workspace/project/core/frontend/src/ui/ui.md",
    "AGENTS.d/rules/workspace/project/core/frontend/task.md",
    "AGENTS.d/rules/workspace/project/core/frontend/glossary.md"
  ],
  "read_decision": {
    "targets": [
      "project",
      "workspace"
    ],
    "hats": [
      "lead",
      "dev",
      "review"
    ],
    "actions": [
      "design",
      "implement",
      "verify",
      "commit"
    ]
  },
  "plan": [
    "先统一 AppShell 与规则，再迁移 TopBar/SideNav 与 store 的跨视图工作区入口；逐页测 1440/1024 与上下文隔离。"
  ],
  "open_questions": []
}
```
