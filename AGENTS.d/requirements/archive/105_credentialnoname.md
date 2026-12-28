<!--
status: done
owner: dev
batch: B59
labels: backend,frontend,credentials,access
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-28
depends: —
scope: project/core,project/modules,project/docs,AGENTS.d/rules/workspace/project
source: human 2026-12-28：凭据单行/去名称/类型短名、全局侧边栏与项目选择器、全局不展示说明类信息及项目配置导出导入讨论确认
design: —
-->

# 凭据去名称与后端内部标识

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
    "R1：凭据不用名称；R3 确认后端内部保留自动生成唯一标识，前端不使用名称。",
    "AccessConfigPanel.vue:231 当前有“凭据名称”输入，rowMeta/remove/delete 通知使用名称；buildCredentialInput 校验 name 必填。",
    "project/core/api/access/service.go:196-199 与 429 要求 credential name；store/access.go:113-119 按项目保持 name 唯一；schema/001_init.sql 的 access_credential.name 用于内部唯一标识；onboarding.go/onboarding task 输出 credential_name。"
  ],
  "purpose": [
    "取消用户填写和维护凭据名称的负担，保持凭据以类型、字段与绑定关系为核心，同时由后端保证内部唯一标识与既有数据兼容。"
  ],
  "goals": [
    "前端凭据列表、编辑、保存、删除通知与表单校验完全不使用名称；用户通过后端类型短名、公开字段和范围绑定识别凭据。",
    "后端手工凭据写入契约取消 name 输入与必填校验；新建手工凭据由后端生成不可变、项目内唯一的内部标识（既存 name 字段保留用于存储/接维/发现兼容）。",
    "更新已有凭据不改变其内部标识；已有手工凭据、发现凭据（只读）和接维计划继续可读可用；CredentialView 对前端不暴露名称（内部/发现契约按需保留）。",
    "前端类型定义/接口调用同步移除 name，测试与种子/回归数据更新为无名称契约。"
  ],
  "non_goals": [
    "不修改平台主密钥、凭据加密算法、自动发现凭据的只读归属与字段校验。",
    "不删除数据库中已有 name 列或已有凭据数据；不改变 discovery 模块内部 credential_name 的兼容语义。",
    "不实现导出导入（由 110 承担）。"
  ],
  "hard_constraints": [
    "名称不得由前端拼装、推导或写入；内部标识只在后端生成并保持项目内唯一。",
    "现有密文、公钥字段、frame/range 绑定与发现凭据不可因去名称而失效；不得回显明文密码或密文。",
    "API 不因缺少 name 拒绝手工新建/更新；已有凭据更新保留内部标识，不因名称重新生成造成重复或冲突。"
  ],
  "acceptance": [
    "后端测试：手工凭据 create 不传 name 成功且内部标识非空、项目内唯一；update 保持内部标识不变；同项目并发生成不冲突；发现凭据流程仍通过；CredentialView 无 name 字段；无明文凭据泄露。",
    "前端源码与浏览器：凭据区无“凭据名称”输入、无名称列/摘要/删除通知；可新增无名称凭据、编辑公钥字段/密码留空不变、删除、保存全部；控制台错误为空。",
    "规则与全量门禁：更新相关前端/API 规则，consistency、go test ./...、go vet ./...、gate.py 通过；独立评审 PASS 无 blocker。"
  ],
  "execution_items": [
    {
      "title": "定义凭据去名称与后端内部标识契约",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "更新受影响前端与 API 规则，明确前端不使用/不提交名称，后端生成项目内唯一不可变内部标识；consistency.py 通过。"
    },
    {
      "title": "实现后端无名称写入与内部唯一标识",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "手工新建不要求 name 并生成唯一内部标识；更新保持标识；CredentialView 不暴露 name；发现/接维兼容；Go 单测覆盖。"
    },
    {
      "title": "移除前端凭据名称交互并更新类型/调用",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "AccessConfigPanel 与 types.ts/api 调用去掉 name 字段、输入、摘要和通知；保存/删除/编辑交互保持可用。"
    },
    {
      "title": "凭据去名称后端与浏览器回归",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "Go 测试、npm build 与浏览器凭据增改删流程通过；无名称输入、无明文密码进 DOM/日志、控制台零错误；保存证据。"
    },
    {
      "title": "凭据去名称独立评审",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立评审核验契约、兼容性、前端无名称与密码安全边界，给出无 blocker 结论。"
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
      "option": "前端本地隐藏名称并继续发送名称",
      "why_rejected": "违反后端唯一真源且不能消除名称维护/冲突。"
    },
    {
      "option": "删除数据库 name 列及全部接维/发现名称",
      "why_rejected": "风险高且破坏既有数据/接维兼容，不代表需要展示给用户。"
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
    "后端先定义无名称输入与内部生成规则，保留 name 存储兼容 layer；前端再移除名称 UI。",
    "用 API/Store 测试证明唯一性、更新保持与发现兼容，再做浏览器回归与独立评审。"
  ],
  "open_questions": []
}
```
