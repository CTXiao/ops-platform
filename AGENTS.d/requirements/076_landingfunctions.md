<!--
status: accepted
owner: lead
batch: B50
labels: function,landing,baseline,collection
priority: p0
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-24
thread: 073
depends: 073,074,075
scope: project/core/api,project/core/internal/store,project/core/internal/runtime,project/core/internal/registry,project/core/main.go,project/modules,project/orchestrations,AGENTS.d/rules/workspace/project/core/api,AGENTS.d/rules/workspace/project/core/internal/store,AGENTS.d/rules/workspace/project/core/internal/runtime,AGENTS.d/rules/workspace/project/modules,AGENTS.d/rules/workspace/project/orchestrations
source: human 2026-12-24：数据落地功能与独立功能
design: —
-->

# 数据落地功能

## 时间线

### R1 · 2026-12-24 17:29 · human

**原始表达（逐字）**

> 继续需求讨论，当前的前端不满意，需要调整：
> - 整体颜色太暗沉了，就简单的黑白+浅色五色即可（青赤黄白黑）
> - 左侧视角功能点了没反应
> - S1、2、3、4、5的按钮，似乎也没实现功能
> - 我希望是一个完整前端，
> - 然后，既然是空项目，但是没有空项目的感觉。是否应该像游戏的逻辑那样，不涉及道德，就不开放区域。不然太多了乱。
> - 比如，你都没项目，看什么后续的对象、流程？
> 检查思考分析

**归纳**

- 背景：当前前端深色、视角点击无内容变化、阶段按钮是占位、空项目仍暴露全部区域。
- 目的：浅色黑白五色；真实可用的完整前端；空项目只开放当前可做区域。
- 要求：视角/阶段必须真实生效；未解锁区域不显示。
- 约束：游戏式解锁，没项目不显示对象/流程。

**AI 分析**

```json
{
  "basis": [
    "human R1",
    "project/core/frontend/src/styles.css：color-scheme dark / 深蓝底 / 渐变",
    "components/SideNav.vue：视角只调 setPerspective",
    "lib/store.ts：perspectiveObjects 未被任何组件使用；setStage 只改本地状态/localStorage",
    "StageHome.vue：S0 按钮直接跳 flows/objects；S1 占位；S3/S4 共用 else",
    "App.vue：无论空库都渲染 SideNav/Inspector/ExecutionDock"
  ],
  "judgement": [
    "事实：不是颜色单点问题，而是主题、导航语义、阶段状态机三层未闭环",
    "事实：4 个视角点击无可见变化，仅流程会切页",
    "推断：应改为功能/编排驱动，未解锁区域不渲染"
  ],
  "impact": [
    "project/core/frontend",
    "AGENTS.d/rules/workspace/project/core/frontend"
  ],
  "open": [
    "功能与流程的关系",
    "阶段是否保留"
  ]
}
```

### R2 · 2026-12-24 20:56 · human

**原始表达（逐字）**

> 补充：
> - S1初始化，有很多子步骤，项目、凭据、目标节点ip，等基础配置
> - S2 采集，又有不同的采集入口，对应了不同的对象、子对象、孙、子子孙孙，等等
> - S3 其他？如果必要
> - 我这里的流程更偏向于数据落地的全部操作；事件、变更，似乎不是所谓的流程，是独立的功能
> - 前端里面的api清单、规则清单等等，都不是流程，都是独立的功能
> 基线：端口可能只是一个判断条件，不够，还需要每个服务的其他特征信息，共同佐证
> 导入交接包，暂时不用实现，保留入口即可
> 其他参考上方继续思考

**归纳**

- 背景：S1 是多子步骤准备；S2 是多采集入口与对象树；S3 待定；事件/变更/API/规则是独立功能。
- 目的：主线聚焦数据落地；基线用多特征佐证；导入交接包只留入口。
- 要求：S1 子步骤、S2 入口树、S3 基线多证据。
- 约束：端口不是唯一基线依据；导入交接包暂不实现。

**AI 分析**

```json
{
  "basis": [
    "human R2",
    "store.ts：stages S0-S4、perspectives 硬编码",
    "StageHome.vue：S1/S2 占位，S3/S4 共用视图",
    "backend router：已有 POST /objects、POST /discoveries；缺凭据/目标/基线/执行控制接口"
  ],
  "judgement": [
    "事实：数据落地主线到基线确认为止；事件/变更/API/规则清单是独立功能",
    "事实：基线需要服务指纹与多特征证据矩阵，不能单点确认",
    "推断：S1 与 S2 是功能组；S3 基线确认是数据可用门"
  ],
  "impact": [
    "前端 IA",
    "对象/关系/证据模型",
    "后端接口"
  ],
  "open": [
    "S3 是否必要",
    "基线特征规则"
  ]
}
```

### R3 · 2026-12-24 21:05 · human

**原始表达（逐字）**

> 这里虽然是前后关系，但是本身是独立的功能，有明确的输入输出，只是编排成了前后关系。

**归纳**

- 背景：S1/S2/S3 之间是前后关系。
- 目的：纠正为“独立功能 + 编排”，不是硬编码阶段。
- 要求：每个功能有明确输入输出，可独立调用。
- 约束：流程只做编排，不吸收功能。

**AI 分析**

```json
{
  "basis": [
    "human R3",
    "V5 workflow 规则：workflow 只编排、传参、聚合、展示，不实现能力",
    "AGENTS.d/rules/workspace/project/orchestrations/workflow.md"
  ],
  "judgement": [
    "事实：功能是原子，流程是编排",
    "推断：前端应为功能目录/面板 + 编排画布；解锁按输入就绪而非阶段号"
  ],
  "impact": [
    "模块 manifest",
    "workflow.yaml",
    "前端路由与状态"
  ],
  "open": [
    "功能声明位置",
    "编排输入映射"
  ]
}
```

### R4 · 2026-12-24 21:11 · human

**原始表达（逐字）**

> 1、嗯
> 2、可以是固定多条，按实际的输入输出关系判断
> 3、是独立的
> 4、是
> 5、落到模块manifest

**归纳**

- 背景：human 确认功能目录 + 编排画布；多条固定编排；采集入口独立；独立功能统一目录；声明落模块 manifest。
- 目的：锁定 B50 设计。
- 要求：manifest 声明 functions 输入输出；workflow 引用 function 并映射输入输出。
- 约束：S1/S2/S3 只作分组；不写死阶段逻辑。

**AI 分析**

```json
{
  "basis": [
    "human R4",
    "project/core/internal/build/types.go：Provides 仅 capabilities/object_types",
    "project/core/internal/registry/workflow.go：步骤仅 capability，无输入映射",
    "project/core/api/modules.go：已有 /modules /workflows /ui/fragments"
  ],
  "judgement": [
    "事实：需新增 provides.functions、handler、inputs/outputs 类型、workflow function/inputs",
    "推断：多条 landing.* 编排按输入输出可满足性判断；API/规则清单由 system 模块声明"
  ],
  "impact": [
    "build/types.go",
    "registry/loader.go",
    "workflow.go",
    "api",
    "frontend"
  ],
  "open": [
    "core handler 注册清单"
  ]
}
```

### R5 · 2026-12-24 21:30 · human

**原始表达（逐字）**

> 按规划全部执行

**归纳**

- 背景：B49 已 landed；B50 规划为 073-076。
- 目的：全部执行 B50。
- 要求：先 manifest/builder，再浅色与解锁，再功能目录/编排画布，最后数据落地功能。
- 约束：按卡依赖顺序与规则执行。

**AI 分析**

```json
{
  "basis": [
    "human R5：按规划全部执行",
    "AGENTS.d/requirements/index.md：B49 landed；下一卡 073",
    "git log：HEAD 11ee04d"
  ],
  "judgement": [
    "事实：B50 拆 073 functionmanifest、074 consolelight、075 functioncatalog、076 landingfunctions",
    "推断：073 先落规则与契约，074/075/076 依赖链推进"
  ],
  "impact": [
    "AGENTS.d/requirements",
    "project/core",
    "AGENTS.d/rules"
  ],
  "open": []
}
```

## 标准需求卡

```json

{
  "background": [
    "R2：S1 是多子步骤（项目、凭据、目标 IP 等）；S2 多采集入口对应对象/子/孙树；S3 基线需多特征佐证；事件/变更/API/规则是独立功能；导入交接包保留入口。",
    "R3-R4：功能独立且有输入输出；固定多条编排；声明落模块 manifest。",
    "073-075 提供 manifest/接口、浅色解锁、功能目录与画布。"
  ],
  "purpose": [
    "把数据落地主线真正跑通：初始化 → 采集 → 基线，并让独立功能进入同一功能目录。"
  ],
  "goals": [
    "S1 功能：项目保存、凭据保存/测试、目标种子登记、连通性预检。",
    "S2 功能：按现有能力声明采集入口（BMC/OS/K8s/MySQL 等），输入输出明确，可独立运行重跑，产出对象树。",
    "S3 功能：服务指纹特征、基线评估/确认/查询；端口不是唯一依据，多特征佐证。",
    "落 landing.init / landing.bmc / landing.k8s / landing.mysql 等固定编排。",
    "system 模块声明 core 功能：API 清单、规则清单、对象查询、事件/变更入口。"
  ],
  "non_goals": [
    "导入交接包不实现，仅保留禁用入口。",
    "不引入新厂商采集实现；网络设备入口仅在能力注册后出现。"
  ],
  "hard_constraints": [
    "凭据只存 secret 引用，不返回明文。",
    "基线必须服务端持久化，禁止 localStorage。",
    "端口只是特征之一；不足则待补充，冲突必须人工核查。",
    "采集入口不写死在前端，未注册能力不显示。",
    "事件/变更/API/规则不进入 landing.* 数据落地编排。"
  ],
  "acceptance": [
    "创建项目、保存凭据、登记目标、预检可独立调用。",
    "BMC/OS/K8s/MySQL 采集入口可运行并返回对象/关系/证据；未注册入口不显示。",
    "基线评估对端口单证据判定待补充，多特征一致判定已佐证，冲突不被确认。",
    "landing.* 编排按输入输出可运行；导入交接包入口禁用。",
    "API/规则清单可作为 core 功能读取；go test、consistency、build、前端构建通过。"
  ],
  "execution_items": [
    {
      "title": "S1 初始化功能",
      "owner": "dev",
      "status": "open",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "项目/凭据/目标/预检功能与接口，凭据不返回明文，存储测试通过"
    },
    {
      "title": "S2 采集入口功能",
      "owner": "dev",
      "status": "open",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "BMC/OS/K8s/MySQL 入口声明与运行，输出对象树/证据，测试通过"
    },
    {
      "title": "S3 服务指纹与基线",
      "owner": "dev",
      "status": "open",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "特征模型、评估/确认/查询、多特征佐证与冲突规则、持久化"
    },
    {
      "title": "landing 编排",
      "owner": "dev",
      "status": "open",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "多条固定编排，输入映射可解析并可运行"
    },
    {
      "title": "system 模块与独立功能",
      "owner": "dev",
      "status": "open",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "system manifest 声明 API/规则清单/对象查询/事件入口；core handler 注册"
    },
    {
      "title": "端到端验证",
      "owner": "review",
      "status": "open",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "S1→S2→S3 主线、独立功能、导入禁用入口、全套测试与门禁通过"
    }
  ],
  "rounds": [
    {
      "id": "R1",
      "at": "2026-12-24 17:29",
      "actor": "human",
      "summary": "前端不满意：深色、视角无反应、阶段按钮占位、空项目暴露全部区域；要求浅色黑白五色与游戏式解锁。"
    },
    {
      "id": "R2",
      "at": "2026-12-24 20:56",
      "actor": "human",
      "summary": "S1 多子步骤、S2 多采集入口树、S3 待定；事件/变更/API/规则是独立功能；基线多特征佐证；导入交接包保留入口。"
    },
    {
      "id": "R3",
      "at": "2026-12-24 21:05",
      "actor": "human",
      "summary": "纠正：各步骤本身是独立功能，有明确输入输出，只是被编排成前后关系。"
    },
    {
      "id": "R4",
      "at": "2026-12-24 21:11",
      "actor": "human",
      "summary": "确认功能目录+编排画布、多条固定编排、采集入口独立、独立功能统一目录、声明落模块 manifest。"
    },
    {
      "id": "R5",
      "at": "2026-12-24 21:30",
      "actor": "human",
      "summary": "要求按规划全部执行。"
    }
  ],
  "rejected_options": [
    {
      "option": "用 localStorage 记基线",
      "why_rejected": "不是服务端事实，不能多端共享与审计"
    },
    {
      "option": "端口命中即判定服务",
      "why_rejected": "端口可复用、可伪装；必须多特征佐证"
    },
    {
      "option": "把事件/变更/API/规则塞进 landing 流程",
      "why_rejected": "它们是独立功能，不应强绑数据落地顺序"
    }
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/project/core/api/rest.md",
    "AGENTS.d/rules/workspace/project/core/internal/store/schema/schema.md",
    "AGENTS.d/rules/workspace/project/core/internal/store/association.md",
    "AGENTS.d/rules/workspace/project/modules/",
    "AGENTS.d/rules/workspace/project/orchestrations/workflow.md"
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
    "先 S1 功能与存储，再采集入口映射现有能力，再基线特征模型与编排，最后独立功能。"
  ],
  "open_questions": []
}
```
