<!--
status: done
owner: lead
batch: B51
labels: frontend,registry,functions,orchestration
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-25
depends: —
scope: project/core/frontend,AGENTS.d/rules/workspace/project/core/frontend
source: human 2026-12-25：注册表完整化与功能/编排定义澄清
design: —
-->

# 注册表补全功能与编排

## 时间线

### R1 · 2026-12-25 13:53 · human

**原始表达（逐字）**

> 总体看着不错。
> - 注册表其实就是所有对象、关系、模块的平铺，这个很清晰。
> - 注册表似乎就可以作为一个完整的信息表存在，挺好。
> - 对象、对象地图，我理解。
> - 功能、编排的定义我还不是很清晰，在注册表里面似乎也没有对应的信息。
> 检查分析思考如何优化。

**归纳**

- 背景：注册表平铺对象/关系/模块清晰，但缺少功能与编排。
- 目的：让注册表成为完整声明台账，并澄清功能/编排定义。
- 要求：补功能、编排声明及交叉引用；改清功能目录与编排画布。
- 约束：不改变已有对象/关系/模块结构。

**AI 分析**

```json
{
  "basis": [
    "human R1",
    "project/core/frontend/src/components/RegistryView.vue：仅渲染 state.objectTypes/state.relations/state.modules",
    "store.ts：已加载 functions 与 orchestrations；/api/v1/functions 与 /api/v1/orchestrations 已存在",
    "FunctionCatalog.vue：只显示标题/ID/side_effect",
    "OrchestrationView.vue：画布/节点/运行面板已有，缺图例与交叉引用"
  ],
  "judgement": [
    "事实：注册表缺功能/编排是前端页面遗漏，不是后端缺数据",
    "事实：功能=独立可调用单元；编排=功能组成的固定 DAG；执行=运行记录",
    "推断：注册表做完整平铺台账，功能目录做可调用视图，编排画布做定义图"
  ],
  "impact": [
    "RegistryView.vue",
    "FunctionCatalog.vue",
    "OrchestrationView.vue",
    "store.ts"
  ],
  "open": [
    "注册表标签结构",
    "流程命名是否改为执行"
  ]
}
```

### R2 · 2026-12-25 14:00 · human

**原始表达（逐字）**

> 好

**归纳**

- 背景：已给出 077 注册表补全方案。
- 目的：按方案实现。
- 要求：注册表增加功能/编排标签与交叉引用，功能目录/编排画布清晰化，流程视角改名。
- 约束：仅前端与前端规则改动。

**AI 分析**

```json
{
  "basis": [
    "human R2：好",
    "上一轮方案：077 registryfunctions，前端使用现有 /api/v1/functions 与 /api/v1/orchestrations"
  ],
  "judgement": [
    "事实：无需后端改动",
    "推断：新增前端卡 077，batch B51，完成后提交并可重新部署"
  ],
  "impact": [
    "project/core/frontend",
    "AGENTS.d/rules/workspace/project/core/frontend"
  ],
  "open": []
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：注册表平铺对象/关系/模块清晰，但看不到功能/编排。",
    "现有 /api/v1/functions 与 /api/v1/orchestrations 已返回声明；RegistryView 未消费。"
  ],
  "purpose": [
    "让注册表成为系统声明完整台账；让功能、编排的定义与调用入口清晰区分。"
  ],
  "goals": [
    "注册表增加对象类型/关系/模块/功能/编排标签与搜索。",
    "功能表展示 ID/名称/分类/模块/输入/输出/副作用/运行方式/被哪些编排引用/操作。",
    "编排表展示 ID/名称/模块/流程输入/步骤/分组/涉及功能/状态/操作。",
    "模块表补对象类型/关系/功能/编排计数；支持关联跳转。",
    "功能目录补所属模块、输入输出、被编排引用；编排画布补图例与功能标题。",
    "流程视角改名执行，统一编排/执行命名。"
  ],
  "non_goals": [
    "不改后端 API 与 manifest。",
    "不新增执行记录功能。"
  ],
  "hard_constraints": [
    "注册表保持平铺表格，不做树。",
    "所有可见行/按钮必须可点击或跳转。",
    "术语统一：功能=独立调用单元；编排=固定 DAG；执行=运行记录；能力=内部 handler。"
  ],
  "acceptance": [
    "注册表 5 个标签均展示对应声明，计数与 /api/v1/* 一致。",
    "功能/编排行可跳转到功能面板/编排画布。",
    "功能目录显示模块与输入输出摘要；编排页有图例。",
    "流程视角显示为执行或移除，不再与编排混淆。",
    "npm run build 与 gate 通过。"
  ],
  "execution_items": [
    {
      "title": "注册表补全功能/编排与交叉引用",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "5 个标签、搜索、计数、行跳转；模块计数"
    },
    {
      "title": "功能目录与编排画布清晰化",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "模块/输入输出/引用编排；图例与功能标题"
    },
    {
      "title": "命名与视角统一",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "流程视角改名执行；术语一致"
    },
    {
      "title": "验证",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "vue-tsc/build、gate、接口计数冒烟通过"
    }
  ],
  "rounds": [
    {
      "id": "R1",
      "at": "2026-12-25 13:53",
      "actor": "human",
      "summary": "注册表平铺清晰，但功能/编排定义不清且注册表无对应信息；要求分析优化。"
    },
    {
      "id": "R2",
      "at": "2026-12-25 14:00",
      "actor": "human",
      "summary": "同意 077 方案并开始实现。"
    }
  ],
  "rejected_options": [
    {
      "option": "把注册表改成树",
      "why_rejected": "用户明确喜欢平铺台账；用标签分类即可"
    },
    {
      "option": "把功能/编排混进模块表",
      "why_rejected": "模块只是声明归属，功能/编排需要独立可检索表格"
    }
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/project/core/frontend/design.md",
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
    "先 store 选中态，再注册表标签，再目录/画布文案，最后构建冒烟。"
  ],
  "open_questions": []
}
```