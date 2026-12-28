<!--
status: done
owner: dev
batch: B59
labels: backend,frontend,export,import,security,transfer
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-28
depends: 109
thread: 105
scope: project/core,project/modules,project/docs,AGENTS.d/rules/workspace/project
source: human 2026-12-28：凭据单行/去名称/类型短名、全局侧边栏与项目选择器、全局不展示说明类信息及项目配置导出导入讨论确认
design: —
-->

# 项目基本信息、手工凭据与网段导出导入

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
    "R2：项目、凭据、网段信息需要导出导入；不能是前端独立功能，必须符合整个项目要求。",
    "R3 确认：方案 A（含凭据密钥的口令加密包）；冲突先报告、人类确认是否覆盖；只做项目基本信息 + 手工凭据 + 网段/绑定；后端内部保留自动生成唯一标识。",
    "现有 core/handover.go CLI 仅导出 objects/relations/artifacts 并能 verify 到内存，不含项目基本信息/凭据/网段，也不能导入数据库；不能把它冒充本次功能。凭据密文由实例主密钥加密，跨实例不可直接解密。"
  ],
  "purpose": [
    "由后端提供版本化、加密、可校验、可审计且事务原子的项目配置迁移能力，让项目基本信息、手工凭据和网段/绑定可安全导出到文件并导入/覆盖到另一项目或实例，同时前端只负责触发与确认，不自己生成或解析迁移包。"
  ],
  "goals": [
    "后端拥有迁移包契约与 API：口令加密（PBKDF2-HMAC-SHA256 随机盐派生 + AES-256-GCM 随机 nonce 认证加密）的版本化迁移包，包含项目基本信息、手工凭据（含密文字段）、网段与显式绑定；包内不出现明文凭据/明文密码/项目敏感信息。",
    "导出接口：POST /api/v1/projects/{id}/exports（以口令生成迁移包并由后端返回文件），仅导出手工凭据与项目网段/绑定；自动发现凭据、对象、证据、候选、基线、执行、artifact、历史不入包。",
    "导入接口：POST /api/v1/projects/imports（multipart 文件+口令+可选 overwrite），后端验证格式/版本/口令/KDF 参数/大小/checksum、凭据类型（来自启用模块）、字段、网段、绑定；全部验证后事务落库；默认创建新项目并重新映射内部 ID/绑定；原实例主密钥不跨实例使用，导入后以目标实例主密钥重新加密凭据。",
    "冲突处理：按项目 code/identity 检测冲突，默认返回结构化冲突报告（已有项目基本信息、网段/凭据/自动发现凭据数量、将替换/删除内容与入包摘要），不写库；仅在请求显式 overwrite=true（由人类在 UI 确认）后在同一项目内覆写项目基本信息、全部网段与全部手工凭据；自动发现凭据不在包中且覆写时删除并在报告中明确列出（重新发现即恢复），不触碰其它对象/证据/执行记录。",
    "审计与安全：导出/导入/覆写写审计（不含口令/密钥/密文/明文）；错误不泄露敏感内容；口令仅用于本次请求内存、不落日志/不持久化；前端口令输入 type=password 并在提交后清空。",
    "前端只在指挥台提供入口：项目卡/接维详情“导出”弹出一次性口令确认并下载后端返回文件；项目组合顶部“导入项目”选择文件+口令调用后端 multipart；冲突时展示后端报告并由人类点击确认覆盖再提交 overwrite=true；成功后刷新项目列表/接维；不做前端 JSON 序列化、解析、加解密或本地存储。"
  ],
  "non_goals": [
    "不导出/导入对象、关系、证据、候选、基线、执行记录、artifact、作业历史或自动发现凭据。",
    "不做 CLI handover 的替代或修改其对象/artifact 导出语义；本次是项目配置迁移能力。",
    "不在前端实现迁移包格式、加解密、ID 重映射或冲突合并；不做明文导出。",
    "不做自动覆盖；覆盖必须经过冲突报告与人类显式确认。"
  ],
  "hard_constraints": [
    "迁移包所有敏感内容（项目基本信息/凭据密文字段/公开字段/网段/绑定）都在认证加密负载内；文件/响应/日志不得出现明文密码、密钥、口令或凭据密文（除迁移包自身加密密文）。",
    "后端为唯一格式 owner：schema_version、KDF 参数、nonce、密文认证、大小/格式校验均由后端定义；前端不得拼包、解包、做加解密或写本地持久化。",
    "导入必须原子：任何格式/口令/类型/字段/网段/绑定/冲突未确认均不产生项目、网段、凭据或半成品；覆盖必须保留原项目 ID 并仅替换约定范围。",
    "复用现有 access.Service/Store 与项目创建/更新校验；不绕过类型注册表、字段校验、网段规范化、绑定约束与主密钥加密；后端内部生成凭据名称（105）且类型短名来自后端（106）。",
    "凭据口令不落日志/数据库/URL；前端仅通过 lib/api.ts 调用接口。"
  ],
  "acceptance": [
    "Go API/安全测试：不同实例/不同主密钥下 export→import 往返成功，项目基本信息、网段规范化/CIDR、手工凭据公钥字段/密文字段、绑定关系完全恢复，导入凭据可被目标实例解密并重新加密；自动发现凭据/对象/证据/执行等未入包。",
    "加密与错误测试：错误口令、篡改负载/格式、未知/不支持 schema_version、缺字段/未知类型/非法网段/非法绑定、超大包均被拒绝且零写入/零半成品；迁移包与日志、错误响应中不含明文凭据/口令；审计记录存在且不含敏感值。",
    "冲突/覆盖测试：重复导入触发冲突报告且不写库；overwrite=true 后原项目 ID 保留、基本信息/网段/手工凭据被替换且绑定重映射正确、自动发现凭据按报告处理、其它对象/证据/执行不变；重复覆盖/边界测试通过。",
    "前端浏览器：在指挥台完成导出（口令输入、下载后端文件）、导入（选择文件+口令）、冲突报告展示、人工确认覆盖再提交、成功后列表刷新；前端无迁移包生成/解析/加解密/本地持久化；控件 1440/1024 可见、无溢出、控制台零错误、口令不残留 DOM。",
    "规则/文档同步（design/task/components/glossary/API 契约）、consistency.py、go test ./...、go vet ./...、npm run build、gate.py 通过；独立评审 PASS 无 blocker。"
  ],
  "execution_items": [
    {
      "title": "定义项目配置迁移包、加密与冲突覆盖契约规则",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "更新前端/API/术语/任务规则与相关工程说明，明确方案 A 包格式/加密、范围仅项目基本信息+手工凭据+网段绑定、冲突报告与 overwrite 语义、事务与审计；consistency.py 通过。"
    },
    {
      "title": "实现后端迁移包加解密、校验、导出导入与覆盖事务",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "实现导出/导入 API 与后端服务/Store 事务：口令派生+AEAD、类型/字段/网段/绑定校验、ID 重映射、目标主密钥重加密、冲突报告/overwrite、审计；前端不参与格式/加密。"
    },
    {
      "title": "实现指挥台导出/导入与冲突确认 UI",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "指挥台项目卡/详情提供导出；项目组合提供导入（文件+口令）；冲突展示已有/入包信息与覆盖确认；调用 lib/api.ts；无前端包生成/解析/本地存储，口令不残留。"
    },
    {
      "title": "导出导入跨实例、错误、覆盖与浏览器回归",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "Go 测试覆盖跨实例不同主密钥往返、错误口令/篡改/未知类型/非法网段/超大包零写入、冲突报告不写库、overwrite 事务替换与保留项目 ID/其它数据、审计脱敏；浏览器完成导出/导入/冲突确认/刷新，1440/1024 无溢出、控制台零错误；保存证据。"
    },
    {
      "title": "项目配置导出导入独立评审",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立评审核验全栈边界、加密/密钥生命周期、零明文与脱敏、原子事务/回滚、冲突人工确认、范围正确性与 UI 回归，给出无 blocker 结论。"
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
      "option": "前端拼接/下载 JSON 或使用 localStorage 保存项目凭据",
      "why_rejected": "违反“不能是前端独立”的要求且无法保证加密、校验、事务与统一模型。"
    },
    {
      "option": "明文导出凭据密钥或直接复制数据库密文到其它实例",
      "why_rejected": "明文违反安全边界；跨实例主密钥不同，密文不可直接解密。"
    },
    {
      "option": "冲突时自动覆盖或自动合并",
      "why_rejected": "R3 要求报告冲突并由人类确认是否覆盖。"
    },
    {
      "option": "复用 handover CLI 当作本次导入导出",
      "why_rejected": "handover 只含对象/关系/artifact 且只校验不写库，不含项目信息/凭据/网段，职责不同。"
    }
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/project/core/frontend/design.md",
    "AGENTS.d/rules/workspace/project/core/frontend/src/components/components.md",
    "AGENTS.d/rules/workspace/project/core/frontend/src/ui/ui.md",
    "AGENTS.d/rules/workspace/project/core/frontend/task.md",
    "AGENTS.d/rules/workspace/project/core/frontend/glossary.md",
    "project/docs/api.md（如存在）或接入/项目迁移文档"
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
    "先定义版本化加密迁移包与后端事务边界；实现导出/导入/冲突覆盖 API 与 Go 测试（跨实例主密钥、加密、零明文、原子）。",
    "再实现指挥台 UI，只做文件上传/下载、口令输入、冲突确认与刷新；最后做后端+浏览器联合回归、独立评审与归档。"
  ],
  "open_questions": []
}
```
