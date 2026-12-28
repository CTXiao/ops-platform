<!--
status: done
owner: dev
batch: B59
labels: backend,frontend,credentials,registry
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-28
depends: 105
thread: 105
scope: project/core,project/modules,project/docs,AGENTS.d/rules/workspace/project
source: human 2026-12-28：凭据单行/去名称/类型短名、全局侧边栏与项目选择器、全局不展示说明类信息及项目配置导出导入讨论确认
design: —
-->

# 凭据类型短名与后端唯一校验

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
    "R1：凭据类型名字太长，要简洁，且必须从底层数据获取，唯一、统一、一致，不前端自定义。R3 接受短名清单。",
    "8 个模块声明凭据类型：os/操作系统、service/服务、system/network_device/网络设备、system/web/Web 页面、server.bmc/ipmi/IPMI、virt/virt_readonly/虚拟化只读目标绑定、openstack/openstack_readonly/OpenStack 只读接入、cluster.k8s/k8s_kubeconfig_readonly/Kubernetes 只读 kubeconfig。",
    "AccessConfigPanel.vue:232 当前显示“标题（type_id）”；access_registry.go:96-115 聚合 credentialTypes 未去重或校验全局唯一。"
  ],
  "purpose": [
    "让凭据类型名称简短统一且对用户唯一，并由模块声明和后端注册表作为唯一来源，前端只读消费。"
  ],
  "goals": [
    "将底层模块声明的 8 个凭据类型 title 改为短名：操作系统、服务、网络设备、Web、IPMI、虚拟化、OpenStack、Kubernetes。",
    "后端在模块/注册表构建或加载阶段校验 credential_types[].id 与 title 非空且全局唯一（至少 enabled 模块投影唯一）；冲突直接报错，不能静默重复覆盖。",
    "前端类型选择与凭据行只显示后端 title（不附加 type_id、无本地翻译/映射、无类型说明）；API credential_types/collectors 名称来自同一后端声明。"
  ],
  "non_goals": [
    "不做前端标题映射表、不在前端拼接短名或改写后端文案。",
    "不修改凭据类型字段集合、字段校验和凭据加密逻辑（105 负责去名称）。",
    "不删除模块声明里的 description 数据本身（109 负责不展示说明）。"
  ],
  "hard_constraints": [
    "8 个类型 id 与短 title 唯一且非空；同一 declaration 中同 id/title 重复或跨模块冲突必须在构建/加载阶段报错。",
    "前端不得维护本地 credential type 标题/缩写表；显示名称必须逐字来自 API。",
    "改名后 API 校验、发现/接维引用类型按 id 而非 title，既有数据 type_id 不变。"
  ],
  "acceptance": [
    "模块声明静态检查：8 个类型 title 精确等于约定短名，id 保持不变；后端构造 catalog 返回同样 title 且无重复。",
    "后端测试：重复 title 或重复 id 的声明在构建/注册表校验中失败并给可定位错误；未知类型仍拒绝创建。",
    "前端浏览器/源码：类型选项显示后端短 title（无“(type_id)”后缀、无本地 title 映射），切换类型字段动态更新且保存成功；control台零错误。",
    "consistency、go test ./...、go vet ./...、gate.py 通过；规则同步；独立评审 PASS。"
  ],
  "execution_items": [
    {
      "title": "定义凭据类型短名与后端唯一真源规则",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "更新前端/模块/API 规则，明确 8 个短名、全局唯一校验与前端只消费后端 title；consistency.py 通过。"
    },
    {
      "title": "更新模块声明短名并实现唯一性校验",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "8 个 module.json 短名落地；构建/注册表校验 id/title 非空唯一并有冲突测试；API 返回一致。"
    },
    {
      "title": "前端凭据类型改为只显示后端短名",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "AccessConfigPanel 去掉（type_id）后缀/本地映射/类型说明，选择与行摘要使用后端 title；保存与测试更新。"
    },
    {
      "title": "凭据类型回归与独立评审",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "build/browser 验证 8 个类型短名显示与切换、无本地映射；配合独立评审核验唯一性校验与兼容性，PASS 无 blocker。"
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
      "option": "前端维护短名映射或截断长标题",
      "why_rejected": "违反底层唯一来源，跨页面/API 不一致。"
    },
    {
      "option": "只改前端显示、不校验后端唯一性",
      "why_rejected": "重复/冲突类型会静默覆盖 title，无法保证统一一致。"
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
    "先改模块 manifest 与构建/注册表校验，再让前端只消费 API title；测试重复/未知类型与 8 个短名。"
  ],
  "open_questions": []
}
```
