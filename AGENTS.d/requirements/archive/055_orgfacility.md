<!--
status: done
owner: lead
batch: B35
labels: object,org,facility,relation
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-23
depends: —
scope: project/modules/org,project/modules/facility,AGENTS.d/rules/workspace/project/modules
source: human 2026-12-23：独立管理对象需求，054 完成后继续
design: —
-->

# 组织与位置对象

## 时间线

### R1 · 2026-12-23 15:50 · human

**原始表达（逐字）**

> 继续

**归纳**

- 背景：组织与位置尚未成为对象。
- 目的：事实：注册表已能承载类型与关系，缺声明
- 要求：以 manifest 声明类型与层级关系。
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human R1：继续",
    "原始需求：项目、省份、客户、项目人员、机房、机架是独立管理对象",
    "054 已支持 manifest 声明 object_types 与 relations",
    "project/modules 现有 13 个节点，无组织与位置模块"
  ],
  "judgement": [
    "事实：注册表已能承载类型与关系，缺声明",
    "推断：先建两组模块，声明类型与层级边，再谈发现执行"
  ],
  "impact": [
    "project/modules/org",
    "project/modules/facility",
    "AGENTS.d/rules/workspace/project/modules"
  ],
  "open": [
    "省份是否作为独立类型"
  ]
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：项目、省份、客户、人员、机房、机架、机位是独立管理对象，不能做字符串属性。",
    "054 已实现类型与关系声明、构建校验与启动同步。",
    "现有 13 个模块中没有组织与位置类型。"
  ],
  "purpose": [
    "把组织与位置纳入注册表，为后续发现、归属与展示提供确定的关系。"
  ],
  "goals": [
    "新增 org 模块，声明 province、customer、project、personnel 四个类型。",
    "新增 facility 模块，声明 datacenter、room、rack、position 四个类型。",
    "声明组织与位置的层级边，以及 server 的归属边。",
    "构建期校验全部通过，启动后接口可见。"
  ],
  "non_goals": [
    "不实现这些对象的采集或导入能力。",
    "不做前端页面。",
    "不实现发现执行器。",
    "不新增实例表。"
  ],
  "hard_constraints": [
    "类型与关系只写在 manifest，不写代码。",
    "身份字段必须声明且唯一。",
    "层级边单向，禁止双向重复声明。",
    "不改变现有 server/os/mysql 类型的归属。"
  ],
  "acceptance": [
    "Scan 通过，节点数为 15。",
    "GET /api/v1/object-types 返回 11 个类型，含 province/project/rack。",
    "GET /api/v1/relations 返回 10 条，含 server→rack 与 rack→room。",
    "重复类型或悬空关系仍被构建期拒绝（既有测试覆盖）。",
    "gate 通过。"
  ],
  "execution_items": [
    {
      "title": "org 与 facility 模块",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "两个模块可被 Scan 加载，类型与关系声明完整"
    },
    {
      "title": "规则镜像",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "模块与 docs 规则镜像齐全，consistency 通过"
    },
    {
      "title": "验证与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "gate 通过，接口输出与声明一致"
    }
  ],
  "rounds": [
    {
      "id": "R1",
      "at": "2026-12-23 15:50",
      "actor": "human",
      "summary": "继续补齐独立管理对象与层级关系。"
    }
  ],
  "rejected_options": [
    {
      "option": "把省份做成字符串属性",
      "why_rejected": "省份需要独立生命周期与关系，字符串无法承载"
    },
    {
      "option": "一次建全部组织子模块",
      "why_rejected": "当前只需要类型与关系，拆细会增加无内容目录"
    }
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/project/modules/org/org.md",
    "AGENTS.d/rules/workspace/project/modules/facility/facility.md"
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
    "两组模块只声明类型与关系，不提供能力。",
    "server 的归属边由 facility 声明，避免改 bmc。"
  ],
  "open_questions": []
}
```
