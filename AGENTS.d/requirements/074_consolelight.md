<!--
status: accepted
owner: lead
batch: B50
labels: frontend,theme,gating,perspective
priority: p0
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-24
thread: 073
depends: 073
scope: project/core/frontend,AGENTS.d/rules/workspace/project/core/frontend
source: human 2026-12-24：浅色五色、空项目解锁、视角与阶段修正
design: —
-->

# 浅色五色与区域解锁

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
    "R1：深色、视角无反应、阶段按钮占位、空项目暴露全部区域。",
    "073 将提供 functions/orchestrations 描述；前端不再硬编码阶段。"
  ],
  "purpose": [
    "重做浅色五色与导航/解锁，让空项目只显示可做功能，视角真实作用于对象工作区。"
  ],
  "goals": [
    "浅色黑白五色 token 并替换全部深色样式。",
    "导航由可用功能/编排与输入就绪驱动；未解锁区域不渲染。",
    "空项目只显示项目创建与禁用导入入口；无侧栏/检查器/dock/阶段按钮。",
    "视角放入对象工作区，切换后真实改变树/列表/地图并按需隐藏无数据视角。",
    "移除 localStorage 阶段覆盖与硬编码 stages。"
  ],
  "non_goals": [
    "不做功能面板与编排画布（075）。",
    "不实现后端业务功能（076）。"
  ],
  "hard_constraints": [
    "颜色只用黑白与青赤黄浅色语义色；无深蓝/渐变。",
    "未解锁区域不显示；直接 URL 进入锁定视图回退当前可用入口。",
    "每个可见按钮必须有真实行为；保留入口导入交接包明确禁用并标注暂未开放。",
    "视角无数据则不显示。"
  ],
  "acceptance": [
    "浅色 token 覆盖样式，源码无旧深蓝/渐变色。",
    "空项目仅显示创建项目与禁用导入入口。",
    "视角切换有明显的树/列表/地图变化，不再只有高亮。",
    "不出现硬编码 S1-S5 可点击死按钮或 localStorage 阶段。",
    "npm run build 与 gate 通过。"
  ],
  "execution_items": [
    {
      "title": "浅色黑白五色主题",
      "owner": "dev",
      "status": "open",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "tokens/样式替换，构建通过，无旧深色残留"
    },
    {
      "title": "空项目与动态导航",
      "owner": "dev",
      "status": "open",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "空项目只渲染 S1 创建/禁用导入；侧栏/检查器/dock 按解锁条件隐藏"
    },
    {
      "title": "视角镜头生效",
      "owner": "dev",
      "status": "open",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "视角切换改变工作区内容与面包屑；无数据视角隐藏"
    },
    {
      "title": "移除阶段覆盖与死按钮",
      "owner": "dev",
      "status": "open",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "删除 stageOverride/localStorage 阶段；无占位跳转按钮"
    },
    {
      "title": "验证",
      "owner": "review",
      "status": "open",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "vue-tsc/build、gate、空项目与视角冒烟通过"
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
      "option": "保留全部菜单仅置灰",
      "why_rejected": "空项目仍然杂乱；游戏式解锁应隐藏未解锁区域"
    }
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/project/core/frontend/design.md",
    "AGENTS.d/rules/workspace/project/core/frontend/src/src.md",
    "AGENTS.d/rules/workspace/project/core/frontend/src/components/components.md",
    "AGENTS.d/rules/workspace/project/core/frontend/src/ui/ui.md"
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
    "先 token 与浅色，再空项目门禁，再视角镜头。"
  ],
  "open_questions": []
}
```
