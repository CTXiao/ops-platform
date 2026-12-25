<!--
status: doing
owner: lead
batch: B52
labels: frontend,objects,map,object-types,taxonomy
priority: p0
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-25
depends: —
scope: project/core/frontend,project/core/internal/build,project/core/internal/registry,project/core/api,project/modules,AGENTS.d/rules/workspace/project/core/frontend,AGENTS.d/rules/workspace/project/core/internal,AGENTS.d/rules/workspace/project/core/api,AGENTS.d/rules/workspace/project/core/build.md
source: human 2026-12-25：对象/地图、功能/编排分类与页面、独立指挥台讨论
design: —
-->

# 对象台账与地图工作区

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
    "project/core/frontend/src/components/ObjectList.vue：默认使用 perspectiveObjects，project 视角过滤掉 credential/target/baseline",
    "ObjectMap.vue：无关系时仍绘制中心孤点；只有选中对象 detail.associations",
    "InspectorPanel.vue：聚焦直接 setView('map')"
  ],
  "judgement": [
    "事实：现网只读检查仅有 1 个 project 对象，对象/地图无数据是实际状态与视角过滤叠加",
    "事实：对象与地图是同一台账的两种投影，不应并列顶级导航"
  ],
  "impact": [
    "ObjectList.vue",
    "ObjectMap.vue",
    "ObjectWorkspace.vue",
    "store.ts",
    "InspectorPanel.vue",
    "TopBar.vue",
    "object_types 声明与 API"
  ],
  "open": [
    "对象分组属性需由 manifest 声明，不能前端硬编码"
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
    "module.json provides.object_types 目前只有 name/display_name/identity",
    "Registry loader.go ObjectTypeRef 未返回分类字段"
  ],
  "judgement": [
    "事实：若前端硬编码资源/组织位置/配置分组会违反声明唯一原则",
    "推断：为 object_type 增加 category/category_title/category_order 并由 builder 统一校验"
  ],
  "impact": [
    "registry loader",
    "build ObjectTypeDecl",
    "各模块 module.json",
    "GET /api/v1/object-types",
    "ObjectList/ObjectMap"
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
    "上一轮方案：指挥台独立为一级入口"
  ],
  "judgement": [
    "事实：对象/地图仍保留在项目工作区，作为二级对象工作区内部切换"
  ],
  "impact": [
    "SideNav",
    "对象工作区",
    "后续 080"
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
    "现有对象页/地图/store 实现"
  ],
  "judgement": [
    "事实：确认按 078 objectmapux 实施并验收"
  ],
  "impact": [
    "AGENTS.d/requirements/078_objectmapux.md"
  ],
  "open": []
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：对象/地图看似无数据、跳转不清。",
    "现网只读检查仅有 1 个 project 对象，无资源对象和关系；旧对象列表默认按 project 视角过滤且地图无关系仍画孤点。",
    "R2：分类属性不得由前端自定义，须来自声明且统一唯一。"
  ],
  "purpose": [
    "把对象工作区做成全量实例台账与真实关系地图，消除误导性跳转和视角过滤。"
  ],
  "goals": [
    "对象与地图合并为对象工作区内清单/地图切换，移出独立地图导航。",
    "清单默认展示全部对象，按声明对象类型分组；支持全部及 manifest 声明的对象分类筛选。",
    "为 object_types 增加 category/category_title/category_order 声明并由 builder 全局校验唯一一致。",
    "地图仅展示声明为非配置证据的对象及真实关系；无关系或配置对象时显示明确空状态，不画孤点。",
    "视角只作用于地图；移除执行视角跳转；进入对象工作区时清除残留类型/分类过滤。"
  ],
  "non_goals": [
    "不新增关系数据或采集实现。",
    "不改变对象存储 schema。",
    "不在本卡实现指挥台或功能/编排页面改版。"
  ],
  "hard_constraints": [
    "对象分类的 ID、标题、顺序只能来自 module.json 的 provides.object_types，前端不得维护本地分类表或标题映射。",
    "同一分类 ID 全系统只能对应同一标题和顺序，builder 校验失败即阻止构建。",
    "地图不展示 credential/target/baseline 等配置证据对象。"
  ],
  "acceptance": [
    "/api/v1/object-types 返回每个类型的 category/category_title/category_order，且所有启用声明分类一致。",
    "builder 拒绝对象类型缺分类、分类标题冲突或分类顺序冲突；go test ./... 通过。",
    "对象导航只出现一个对象入口；清单/地图在同一工作区内切换。",
    "清单默认显示全部对象，并按声明的 category_title 提供筛选项；切回对象导航不保留陈旧 typeFilter。",
    "无关系时地图不渲染孤立节点，显示空状态说明；配置对象不进入地图。"
  ],
  "execution_items": [
    {
      "title": "对象分类声明与 registry/API 输出",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "ObjectTypeDecl/ObjectTypeRef/API 返回分类字段；全部对象类型标注声明；builder 校验分类一致性与唯一性"
    },
    {
      "title": "对象清单/地图工作区与跳转修复",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "合并导航、清单全量分组与声明筛选、地图真实关系与空状态、视角仅作用地图"
    },
    {
      "title": "规则同步与验证",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "更新前端/registry/API/builder 规则；go test ./...、npm run build 通过"
    },
    {
      "title": "独立评审",
      "owner": "review",
      "status": "doing",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "核对声明唯一性、对象交互与冒烟证据，无 blocker"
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
    "AGENTS.d/rules/workspace/project/core/frontend/src/components/components.md",
    "AGENTS.d/rules/workspace/project/core/internal/build/build.md",
    "AGENTS.d/rules/workspace/project/core/internal/registry/registry.md",
    "AGENTS.d/rules/workspace/project/core/api/rest.md",
    "AGENTS.d/rules/workspace/project/core/build.md"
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
    "先声明模型与 builder/loader/API，再改对象工作区组件与 store，最后更新规则并跑全量测试。"
  ],
  "open_questions": []
}
```