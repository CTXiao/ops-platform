<!--
status: done
owner: dev
batch: B59
labels: frontend,copy,ux,layout
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-28
depends: 108
thread: 105
scope: project/core,project/modules,project/docs,AGENTS.d/rules/workspace/project
source: human 2026-12-28：凭据单行/去名称/类型短名、全局侧边栏与项目选择器、全局不展示说明类信息及项目配置导出导入讨论确认
design: —
-->

# 全局不展示说明类非业务信息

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
    "R1：注释、备注、补充、说明、AI记录等等信息别展示；R3 确认保留错误/告警、确认/高危提示与输入格式约束。",
    "当前前端仍展示大量说明：AccessConfigPanel 提示、CommandCenter next-action summary/空状态说明、Patrol 卡片 hint、FunctionPanel/OrchestrationView/ProjectActionsView description、ObjectMap/List/Execution/Access/ProjectActions 的 UiEmpty description、UiPanel 说明及 canvas legend/canvas-hint/source 行等。",
    "当前前端未发现独立 AI 记录/备注字段；需以规则禁止后续出现，并把现有说明类字段统一从 UI 移除（不删除后端业务数据/源码注释）。"
  ],
  "purpose": [
    "让 UI 只呈现业务数据、状态、计数、操作标签与必须的异常/确认/安全/格式提示，去掉解释性噪音，保持界面直接可操作。"
  ],
  "goals": [
    "移除页面与组件中所有注释/备注/补充/说明/帮助段落/字段描述/AI 记录/说明性 summary/hint/legend/source 文案的展示，包括 UiEmpty description、CommandCenter next-action summary、Patrol 卡片说明、功能/编排/作业 description、FunctionPanel 字段 description、AccessConfigPanel 来源行等。",
    "将 UiEmpty 收敛为标题+操作（不再渲染 description），更新调用处；UiPanel hint 只保留数据计数/单位（如 N 条），移除实现说明/来源/extends 等注释性 hint；字段标签使用字段 name/label，不使用描述段。",
    "保留并明确：错误/告警、确认/破坏性/只读/独占/高危提示、必要的凭据加密与输入格式约束、字段标签/数据值/状态/计数/搜索占位格式。",
    "建立规则：前端不展示注释/备注/补充/说明/字段描述/AI 记录/来源说明等非业务信息；后端字段若继续存在仅在 API/文档中保留，不进入 DOM。"
  ],
  "non_goals": [
    "不删除后端数据、API 字段、模块 manifest 的 description 数据或源码注释。",
    "不去掉错误、告警、确认/高危、只读/安全、输入格式约束与业务字段标签。",
    "不改变业务逻辑、数据值、状态、计数与操作流程（105-108 负责）。"
  ],
  "hard_constraints": [
    "DOM 中不得展示注释/备注/补充/说明/字段描述/AI 记录/说明性 summary/hint/legend/source；UiEmpty/UiPanel 等共享组件不得成为绕过入口。",
    "必须保留并经测试验证：错误/告警（含失败/漂移/过期等状态原因）、确认/破坏性/独占高危提示、只读/加密安全说明、必要输入格式约束、字段标签/数据/状态/计数。",
    "不引入第二套文案来源/前端翻译表；只移除说明，不改变字段与状态语义。"
  ],
  "acceptance": [
    "静态与 DOM 审计：除白名单（错误/告警、确认/高危/只读/安全、输入格式约束、字段标签/数据/状态/计数）外，前端组件无说明性 ui-hint/description/hint/summary/legend/source 渲染；UiEmpty 不渲染 description；页面无“未提供描述”/说明段/AI 记录/备注字段。",
    "功能回归：凭据/网段/接入运行/对象/巡检/访问/作业/执行记录/平台能力/指挥台 1440×900 与 1024×900 全部可操作、关键状态、错误/确认/安全/格式提示仍可见可用；控制台零错误、无溢出。",
    "规则与门禁：更新 design/components/ui/task 规则并废止 102 中允许的解释性文案白名单；consistency.py、npm run build、gate.py 通过；独立评审 PASS 无 blocker；保存前后文本/截图证据。"
  ],
  "execution_items": [
    {
      "title": "定义全局禁显说明类信息与保留白名单规则",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "更新前端设计/组件/ui/任务规则，明确禁止展示说明/备注/补充/AI记录/字段描述/来源说明，列出必须保留的异常/确认/安全/格式/数据信息；一致性通过。"
    },
    {
      "title": "移除前端说明类文案与通用描述渲染",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "清理所有说明性 ui-hint/summary/legend/source/description/hint 展示；UiEmpty 不渲染 description；保留白名单提示、标签、状态、计数、格式约束。"
    },
    {
      "title": "全局文案与功能浏览器回归",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "静态清单与 1440/1024 浏览器逐页验证删除项不残留、保留项（错误/告警/确认/安全/格式/数据/状态/计数）仍可达，交互正常、无溢出、控制台零错误；保存证据。"
    },
    {
      "title": "全局去说明独立评审",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立评审核验无说明性信息残留、无必要安全/确认/错误/格式信息丢失、共享组件不收 description 展示，给出无 blocker 结论。"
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
      "option": "仅删除 .ui-hint 文本",
      "why_rejected": "仍会通过 UiEmpty description、summary、description 字段、legend 等展示说明。"
    },
    {
      "option": "连同错误/确认/安全/格式约束全部删掉",
      "why_rejected": "R3 明确保留这些必要信息。"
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
    "先清共享组件与规则，再按页面逐一清掉说明性文案并验证白名单；以 DOM/静态清单和截图作为证据。"
  ],
  "open_questions": []
}
```
