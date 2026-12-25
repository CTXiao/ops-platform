<!--
status: done
owner: lead
batch: B52
labels: frontend,functions,orchestration,taxonomy,layout
priority: p0
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-25
depends: 078
scope: project/core/frontend,project/core/internal/build,project/core/internal/registry,project/core/api,project/modules,project/orchestrations,AGENTS.d/rules/workspace/project/core/frontend,AGENTS.d/rules/workspace/project/core/internal,AGENTS.d/rules/workspace/project/core/api,AGENTS.d/rules/workspace/project/core/build.md
source: human 2026-12-25：对象/地图、功能/编排分类与页面、独立指挥台讨论
design: —
-->

# 功能与编排声明分类及高密度布局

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
    "FunctionCatalog.vue：categoryTitles 本地映射、信息密度低",
    "OrchestrationView.vue：编排无分类字段，运行面板与节点表单常驻",
    "RegistryView.vue：categoryTitles 与 sideEffectTitle 本地映射"
  ],
  "judgement": [
    "事实：当前前端自定义分类标题，编排无法按声明分类",
    "事实：功能与编排未按底层工具/上层组合分清主次"
  ],
  "impact": [
    "FunctionCatalog.vue",
    "FunctionPanel.vue",
    "OrchestrationView.vue",
    "OrchestrationCanvas.vue",
    "WorkflowRunPanel.vue",
    "RegistryView.vue",
    "store.ts"
  ],
  "open": [
    "分类字段命名与唯一性校验口径"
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
    "FunctionDecl 只有 category 字符串；workflowDoc 无分类字段",
    "Registry loader.go FunctionRef/Workflow 可扩展"
  ],
  "judgement": [
    "事实：分类标题/顺序/属性须在 module.json 与 workflow.yaml 中声明并由 builder 全局校验",
    "事实：前端必须删除所有本地分类标题映射"
  ],
  "impact": [
    "build/types.go",
    "build/functions.go",
    "build/orchestrations.go",
    "registry loader/workflow",
    "api/functions.go",
    "全部 function/workflow 声明"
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
    "指挥台将独立为一级入口，编排/功能属于项目工作区"
  ],
  "judgement": [
    "事实：编排作为作业主线，功能作为底层工具；侧栏分组到 080 落地"
  ],
  "impact": [
    "079 页面布局",
    "080 SideNav 分组"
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
    "078 对象分类基线"
  ],
  "judgement": [
    "事实：确认按 079 functiontaxonomyux 实施；复用统一分类校验"
  ],
  "impact": [
    "AGENTS.d/requirements/079_functiontaxonomyux.md"
  ],
  "open": []
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：功能是底层工具、编排是上层数据/作业组合，现页面密度低、缺分类。",
    "R2：分类属性必须来自 module/workflow 声明，统一且唯一，前端不得自定义。",
    "现有 FunctionCatalog/RegistryView 存在本地 categoryTitles 与 sideEffectTitle。"
  ],
  "purpose": [
    "让声明成为分类唯一来源，并让功能/编排页面具备清晰职责、高密度主从布局与可追溯分类。"
  ],
  "goals": [
    "FunctionDecl 增加 category_title/category_order/subject_types/audience；Workflow 增加 category/category_title/category_order/subject_types/description；全部现有声明补齐。",
    "builder 汇总 object_types/functions/workflows 的分类声明，校验分类 ID 与标题全局唯一、同一 ID 的标题/顺序一致；不同 ID 可在各自声明域复用排序值；校验 subject_types 已声明对象类型、audience 枚举。",
    "API functions/orchestrations 返回声明分类属性。",
    "删除 FunctionCatalog/RegistryView/FunctionPanel 等本地分类与副作用标题映射，统一显示 API 声明值。",
    "功能页改为可搜索/按声明分类及属性筛选的高密度主从布局，右侧展示声明属性、被引用与运行表单。",
    "编排页改为顶部分类筛选、左侧紧凑列表、中间画布、右侧节点详情，运行整条编排移入右侧抽屉。"
  ],
  "non_goals": [
    "不新增或改写业务流程能力实现。",
    "不更改执行运行时或运行 API 请求结构。",
    "不以硬编码前端分类顺序替代 manifest/workflow 声明顺序。"
  ],
  "hard_constraints": [
    "分类 ID/标题/顺序、适用对象、受众、副作用、运行方式只能来自声明；前端只排序、筛选、展示。",
    "同一分类 ID 只能有一个标题与顺序；同一标题只能对应一个 ID；冲突必须构建失败。",
    "subject_types 引用的名称必须是已声明对象类型。"
  ],
  "acceptance": [
    "全部现有 functions 与 workflows 均带完整声明分类属性；/api/v1/functions 与 /api/v1/orchestrations 返回这些字段。",
    "builder 单测覆盖分类标题冲突、同一分类顺序冲突、subject_types 缺失或未声明、audience 非法；go test ./... 通过。",
    "前端搜索不到 categoryTitles、sideEffectTitle 等本地分类/标题映射。",
    "功能页具备搜索、分类筛选、属性筛选、紧凑列表与右侧详情/运行表单。",
    "编排页具备声明分类筛选、左列表/中画布/右节点详情与运行抽屉；npm run build 通过。"
  ],
  "execution_items": [
    {
      "title": "功能/编排分类契约与 builder 校验",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "manifest/workflow 字段、registry/API 输出、builder 全局唯一校验与回归测试"
    },
    {
      "title": "现有声明补齐与前端功能页改版",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "全部模块函数与工作流标注；功能页高密度主从与运行表单；无本地分类映射"
    },
    {
      "title": "编排与注册表页面改版",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "编排分类筛选、三栏布局、节点详情、运行抽屉；注册表展示声明分类属性"
    },
    {
      "title": "规则同步与验证",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "同步 builder/registry/REST/前端规则；go test ./...、npm run build、consistency 通过"
    },
    {
      "title": "独立评审",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "核对分类唯一性、API 返回与页面信息密度/交互证据，无 blocker"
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
    "先扩展 build/registry/API 与声明数据，再改前端类型与组件，最后更新规则和全量验证。"
  ],
  "open_questions": []
}
```