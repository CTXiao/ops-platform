<!--
status: accepted
owner: lead
batch: B52
labels: frontend,overview,commandcenter,navigation
priority: p0
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-25
depends: 079
scope: project/core/frontend,AGENTS.d/rules/workspace/project/core/frontend
source: human 2026-12-25：对象/地图、功能/编排分类与页面、独立指挥台讨论
design: —
-->

# 独立指挥台与项目工作区导航

## 时间线

### R1 · 2026-12-25 14:10 · human

**原始表达（逐字）**

> 对象和对象地图里面好像没数据。
> 对象和对象地图按钮跳转好像不太对。
> 对象/地图里面放什么信息？每个对象采集后的清单吗？
> 功能更像工具本身底层能力；功能页信息密度太低；功能是否应有合适属性分类；功能页面布局要改。
> 编排更像基于数据层面的上层能力；页面布局、密度、分类同样优化。

**归纳**

- 背景：对象/地图看似无数据、按钮跳转不清；功能是底层工具、编排是上层组合，现有页面密度低且缺声明分类。
- 目的：识别对象/地图、功能与编排页面问题并明确优化方向。
- 要求：说明对象/地图展示内容并修复跳转；功能与编排增加合适分类、提高信息密度并改布局。
- 约束：功能是底层工具原子，编排是上层数据/作业组合；对象与地图是同一台账的投影。

**AI 分析**

```json
{
  "basis": [
    "human R1",
    "StageHome.vue：journey 由对象数量推导 S1/S2/S3，仅展示统计/最近执行；空态给功能目录按钮",
    "store.ts：journey、availableViews.home、setPerspective 的 flow 跳转"
  ],
  "judgement": [
    "事实：总览混合阶段引导与统计仪表盘，无法回答下一步做什么",
    "事实：假阶段 S3 与真实基线状态不一致"
  ],
  "impact": [
    "StageHome.vue",
    "CommandCenter.vue",
    "store.ts",
    "App.vue",
    "TopBar.vue",
    "SideNav.vue",
    "styles.css"
  ],
  "open": [
    "总览具体形态与导航层级"
  ]
}
```

### R2 · 2026-12-25 14:20 · human

**原始表达（逐字）**

> 补充：
> - 分类的属性不能是前端自定义的，要是module内、workflow内容这些自带的定义，统一的、唯一的才对哦。
> - 总览页面现在也不太行，说不上来怎么优化，就是不对

**归纳**

- 背景：已提出分类属性与总览的补充要求。
- 目的：保证分类的权威来源唯一并继续优化总览。
- 要求：分类属性由 module/workflow 自带定义、统一唯一；优化总览页面。
- 约束：前端不得自定义分类属性。

**AI 分析**

```json
{
  "basis": [
    "human R2",
    "总览页面仍不满意"
  ],
  "judgement": [
    "事实：需要将总览改为项目指挥台，围绕状态、下一步、准备度、可用编排、最近异常组织"
  ],
  "impact": [
    "指挥台内容模型"
  ],
  "open": []
}
```

### R3 · 2026-12-25 14:24 · human

**原始表达（逐字）**

> 补充：
> - 总览既然是指挥台，那不如独立出来，而不是与对象、他们放在同一个菜单级别

**归纳**

- 背景：已提出总览作为指挥台独立出来。
- 目的：明确指挥台的导航层级。
- 要求：将总览作为一级指挥台独立，不与对象、功能、编排等处于同一菜单级别。
- 约束：指挥台是独立入口，项目侧栏只服务工作区。

**AI 分析**

```json
{
  "basis": [
    "human R3",
    "总览作为指挥台应独立，不与对象同级"
  ],
  "judgement": [
    "事实：指挥台作为顶栏一级入口和独立全宽页面；侧边栏只在项目工作区显示，作业/资产/工具/资料分组"
  ],
  "impact": [
    "App.vue 模式切换",
    "TopBar.vue 指挥台按钮",
    "SideNav.vue 分组",
    "ViewKey/URL"
  ],
  "open": []
}
```

### R4 · 2026-12-25 14:25 · human

**原始表达（逐字）**

> 没问题，全部执行

**归纳**

- 背景：human 已确认 078–080 整体方案。
- 目的：按已确认方案全部实施并交付。
- 要求：完成对象/地图工作区、声明分类与功能/编排改版、独立指挥台，并验证、提交、部署。
- 约束：分类只能来自声明且统一唯一；指挥台为独立一级入口。

**AI 分析**

```json
{
  "basis": [
    "human R4：没问题，全部执行",
    "078/079 已确认"
  ],
  "judgement": [
    "事实：确认按 080 overviewux 实施独立指挥台与项目导航"
  ],
  "impact": [
    "AGENTS.d/requirements/080_overviewux.md"
  ],
  "open": []
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：总览页面不行；现 StageHome 以 journey 假阶段与空统计卡片为主。",
    "R2/R3：总览应成为指挥台并独立于对象等菜单。"
  ],
  "purpose": [
    "让平台首页回答当前项目状态、下一步行动和最近异常，并建立清晰的一级指挥台/二级项目工作区层级。"
  ],
  "goals": [
    "新增独立 CommandCenter：项目状态、唯一主下一步、准备度清单（项目/凭据/目标/资源/基线）、按 workflow 声明分类分组的可用编排入口、需关注执行与最近执行、注册表摘要。",
    "不同数据状态给出不同主操作：缺初始化配置→初始化编排；无资源→数据落地编排；无基线→基线功能；已有基线→查看对象/执行。",
    "移除总览的 S1/S2/S3 假阶段与零填充统计块。",
    "指挥台为顶栏一级入口、独立全宽页面，不显示项目工作区侧栏；顶栏显示当前项目，点击返回指挥台。",
    "SideNav 仅项目工作区内显示，分组：作业（编排、执行）、资产（对象）、工具（功能）、资料（注册表）；移除独立地图/总览菜单。"
  ],
  "non_goals": [
    "不在指挥台直接内嵌运行整条编排或复制对象/功能/执行明细页。",
    "不新增后端 API 或改变执行逻辑。",
    "不修改对象/功能/编排业务模型。"
  ],
  "hard_constraints": [
    "分类、阶段和入口都来自声明与真实状态，不在前端硬编码阶段按钮或分类标题。",
    "指挥台是独立一级入口，不与对象等功能同级。",
    "没有数据时不显示全零统计卡片；最近执行为空只保留轻量提示。"
  ],
  "acceptance": [
    "默认根视图为指挥台，URL 可复现；点击顶栏指挥台从任意项目页返回，进入项目页恢复对应 SideNav 分组。",
    "空项目走 Onboarding；有项目时指挥台在缺配置、无资源、有资源无基线、有基线四类状态给出对应主操作与真实计数。",
    "指挥台编排入口按 workflow 声明的 category/category_title/category_order 分组，点击直达对应编排页。",
    "侧栏不再出现总览与对象地图，只保留编排/执行/对象/功能/注册表且按职责分组。",
    "后端 go test ./...、前端 npm run build、consistency 通过；现网部署后首页/接口冒烟与页面检查通过。"
  ],
  "execution_items": [
    {
      "title": "指挥台数据模型与独立页面",
      "owner": "dev",
      "status": "open",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "新增 CommandCenter 与状态推导；四类状态主操作/准备度/编排分组/执行与注册表摘要"
    },
    {
      "title": "一级指挥台与二级项目工作区导航",
      "owner": "dev",
      "status": "open",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "TopBar 独立入口、SideNav 分组隐藏逻辑、默认视图与 URL/旧链接兼容、移除 StageHome"
    },
    {
      "title": "样式、规则同步与验证",
      "owner": "dev",
      "status": "open",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "样式响应式且浅色五色；规则同步；go test、npm run build、consistency 通过"
    },
    {
      "title": "独立评审与现网验证",
      "owner": "review",
      "status": "open",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "核对各状态下指挥台行为、导航层级、回归证据与现网冒烟，无 blocker"
    }
  ],
  "rounds": [
    {
      "id": "R1",
      "at": "2026-12-25 14:10",
      "actor": "human",
      "summary": "对象和对象地图里似乎没数据、按钮跳转不对，要求明确对象/地图展示内容；功能页密度低、应有分类并改布局；编排页布局、密度、分类同样优化。"
    },
    {
      "id": "R2",
      "at": "2026-12-25 14:20",
      "actor": "human",
      "summary": "补充要求分类属性不得由前端自定义，必须来自 module/workflow 自带定义并统一唯一；总览页面仍不满意需优化。"
    },
    {
      "id": "R3",
      "at": "2026-12-25 14:24",
      "actor": "human",
      "summary": "补充要求总览作为指挥台独立出来，不与对象等功能菜单同级。"
    },
    {
      "id": "R4",
      "at": "2026-12-25 14:25",
      "actor": "human",
      "summary": "同意完整方案，全部执行。"
    }
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/project/core/frontend/design.md",
    "AGENTS.d/rules/workspace/project/core/frontend/glossary.md",
    "AGENTS.d/rules/workspace/project/core/frontend/src/src.md",
    "AGENTS.d/rules/workspace/project/core/frontend/src/components/components.md"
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
    "先实现指挥台状态与页面，再切换壳体导航与 URL，最后清理旧样式与规则并验证部署。"
  ],
  "open_questions": []
}
```