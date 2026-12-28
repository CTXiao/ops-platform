<!--
status: done
owner: dev
batch: B59
labels: frontend,credentials,layout
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-28
depends: 106
thread: 105
scope: project/core,project/modules,project/docs,AGENTS.d/rules/workspace/project
source: human 2026-12-28：凭据单行/去名称/类型短名、全局侧边栏与项目选择器、全局不展示说明类信息及项目配置导出导入讨论确认
design: —
-->

# 凭据单行编辑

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
    "R1：凭据添加占用空间太多，最好一次只有一行；R3 确认“每条占一行”。",
    "AccessConfigPanel.vue 目前顶部凭据列表 + 选中后独立 credential-editor（名称/类型/来源/字段网格/范围 details/保存按钮），纵向堆积且挤占三栏工作台空间。",
    "105 已去名称，106 已统一短名；本卡在其基础上重排凭据栏。"
  ],
  "purpose": [
    "让凭据配置高密度、可一屏扫读，每条凭据只占一行，减少纵向占用并保留全部增改删与安全绑定能力。"
  ],
  "goals": [
    "凭据栏改为行式编辑：每条已保存凭据或草稿占一行，行内直接编辑类型、该类型声明的公开/密文字段与范围绑定摘要；不再渲染独立的大编辑面板/选中编辑器。",
    "列头保留“添加凭据”和“保存全部凭据”；点击添加只追加一行新草稿；每行可删除/移除（自动发现只读行禁用编辑且无删除）。",
    "行内所有字段在单行内横向布局，空间不足时行内横向滚动；范围绑定用行内紧凑入口/浮层选择器，不撑高行；已有绑定显示摘要、修改可展开选择后收起；同一时间保持一个清晰编辑焦点。",
    "继续支持多条草稿、保存全部、密码留空保持、范围绑定约束（先保存网段、同类型范围一条专用凭据）；不泄露明文密码。"
  ],
  "non_goals": [
    "不修改凭据/网段后端 API 与加密规则（105/106/110 各自负责）。",
    "不改变凭据类型字段定义或删除网段/接入运行栏。",
    "不做前端自定义凭据类型或名称。"
  ],
  "hard_constraints": [
    "每条凭据（含草稿）为单一横向行；行高度受控且不得纵向展开成多行表单；长字段/多字段类型通过行内横向滚动或紧凑浮层处理，不产生页面级横向/纵向溢出。",
    "三栏工作台在 1440×900 与 1024×900 下仍同排可见且页面高度不超过视口；凭据栏内部滚动。",
    "范围选择必须保持显式绑定校验与不可编辑自动发现语义；保存/删除/密码不回显/键盘可达。"
  ],
  "acceptance": [
    "DOM/浏览器：凭据栏不存在独立 credential-editor 大编辑器；已保存手工凭据、自动发现只读凭据与新增草稿均各自单行呈现，行高一致/不超过控件行高合理范围（单行验证所有字段元素同一行）；多条草稿、删除、保存全部全部可用。",
    "交互/安全：已有密码输入留空保存保持密文不变；保存后不把明文密码写入 DOM/控制台/状态；范围绑定可打开/选择/收起并满足同类型专用校验；自动发现行不可编辑/删除。",
    "响应式：1440×900 与 1024×900 下三栏同排、页面高度保持视口、无页面级横向溢出，凭据单行横向滚动可用；浏览器控制台零错误。",
    "npm build、gate.py、consistency 通过；独立评审 PASS 无 blocker；保存 1440/1024 截图与 DOM/交互断言。"
  ],
  "execution_items": [
    {
      "title": "定义凭据单行编辑与紧凑布局规则",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "更新前端设计/组件/任务规则，明确每条凭据一行、行内字段、范围紧凑选择、多草稿与只读语义；consistency.py 通过。"
    },
    {
      "title": "实现凭据栏单行编辑布局与范围选择",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "AccessConfigPanel 与样式改为单行凭据行；移除大编辑器；保留添加/删除/保存全部/密码留空/范围绑定/只读；1440/1024 三栏同排。"
    },
    {
      "title": "凭据单行浏览器与安全回归",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "验证单行 DOM/尺寸、多草稿保存、已有密码不回显、范围绑定、只读凭据、键盘可达、无溢出、控制台零错误；保存证据。"
    },
    {
      "title": "凭据单行独立评审",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立评审核验单行布局、状态/范围/密码语义与响应式，给出无 blocker 结论。"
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
      "option": "保留列表+选中编辑区，只压缩 padding",
      "why_rejected": "仍有独立编辑区与重复状态，不能实现每条凭据一行。"
    },
    {
      "option": "固定显示类型+用户名+密码，忽略特殊类型字段",
      "why_rejected": "会丢失 OpenStack/Kubernetes 等类型的声明字段。"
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
    "按单行行组件重构凭据栏，类型驱动渲染字段并用紧凑浮层处理范围绑定；浏览器验证行高/三栏/密码安全。"
  ],
  "open_questions": []
}
```
