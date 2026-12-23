<!--
status: done
owner: lead
batch: B34
labels: registry,object,relation,discovery
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-23
depends: —
scope: project/core/internal/build,project/core/internal/registry,project/core/api,project/core/main.go,AGENTS.d/rules/workspace/project/core
source: human 2026-12-23：关系与发现顺序需求，052/053 完成后继续
design: —
-->

# 对象类型与关系注册表

## 时间线

### R1 · 2026-12-23 15:22 · human

**原始表达（逐字）**

> 继续

**归纳**

- 背景：R1 继续推进关系与发现顺序。
- 目的：事实：对象类型只由能力运行时临时写入，无全局声明与校验
- 要求：类型与关系由 manifest 唯一声明。
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human R1：继续",
    "R1 原始需求：模块关系应为确定关系，层级随开发演化；发现顺序适用于所有发现流程",
    "project/core/api/storage/storage.go：association.kind 为自由字符串",
    "project/modules/**/module.json：只声明 compatibility.object_types，不声明类型与关系",
    "052/053 已完成对象身份与配方落库"
  ],
  "judgement": [
    "事实：对象类型只由能力运行时临时写入，无全局声明与校验",
    "事实：关系 kind 无注册表，任意字符串都能入库",
    "推断：应把类型与关系声明进 manifest，构建期校验，启动时同步"
  ],
  "impact": [
    "project/core/internal/build",
    "project/core/api/registry 视图",
    "project/core/main.go",
    "AGENTS.d/rules/workspace/project/core/internal/store/association.md"
  ],
  "open": [
    "发现顺序是否与关系同表声明"
  ]
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：模块关系必须是确定关系，不能推导；发现顺序适用于所有发现流程。",
    "现状：object_type 只在能力运行时按需写入，没有全局声明与去重。",
    "现状：association.kind 是自由字符串，没有注册表校验。",
    "052、053 已完成身份落库与配方引擎，具备声明注册表的条件。"
  ],
  "purpose": [
    "让对象类型与关系由 manifest 唯一声明，构建期拒绝重复与悬空引用。",
    "让发现顺序成为声明数据，而不是代码里的固定次序。"
  ],
  "goals": [
    "module.json 增加 provides.object_types 与 relations 声明。",
    "relations 记录 source/target/semantics/cardinality，可选 discovery 场景与序号。",
    "构建期校验类型全局唯一、关系两端已声明、关系三元组唯一、场景内序号唯一。",
    "启动时把声明的对象类型同步进 object_type 表。",
    "提供只读接口查看类型与关系。"
  ],
  "non_goals": [
    "不实现发现执行器与 stage 编排。",
    "不在本卡强制 association 写入校验，留到下一卡。",
    "不新增项目、机房、机架等对象模块。",
    "不做关系图遍历查询。"
  ],
  "hard_constraints": [
    "类型名与关系三元组全局唯一，重复即构建失败。",
    "关系两端必须是已声明类型；禁止悬空边。",
    "同一场景内发现序号唯一且从 1 递增，不跳号。",
    "声明只进 manifest，不允许在 Go 里硬编码类型或关系清单。"
  ],
  "acceptance": [
    "两个模块声明同名对象类型时 Scan 返回错误。",
    "关系引用未声明类型时 Scan 返回错误。",
    "同一 (source,target,semantics) 重复声明时 Scan 返回错误。",
    "同一场景内重复序号时 Scan 返回错误。",
    "启动后 GET /api/v1/object-types 与 /api/v1/relations 返回声明内容，且一致性检查通过。"
  ],
  "execution_items": [
    {
      "title": "manifest 类型与关系声明",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "结构体、解析与全局校验完成，重复与悬空引用有测试"
    },
    {
      "title": "启动同步与只读接口",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "启动后类型表与声明一致，两个接口有测试"
    },
    {
      "title": "同步规则",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "association 与 build 规则更新，consistency 通过"
    },
    {
      "title": "验证与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "go test、gate 通过"
    }
  ],
  "rounds": [
    {
      "id": "R1",
      "at": "2026-12-23 15:22",
      "actor": "human",
      "summary": "继续推进关系注册表与发现顺序。"
    }
  ],
  "rejected_options": [
    {
      "option": "把类型与关系放进数据库表当唯一事实",
      "why_rejected": "构建期无法校验，版本无法随代码评审"
    },
    {
      "option": "继续由能力运行时临时写类型",
      "why_rejected": "重复声明与拼写错误无法发现"
    }
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/project/core/internal/store/association.md",
    "AGENTS.d/rules/workspace/project/core/build.md",
    "AGENTS.d/rules/workspace/project/core/api/rest.md"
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
    "先扩展 manifest 与全局校验，再做启动同步，最后加只读接口。",
    "发现顺序先只声明与校验，执行留到下一卡。"
  ],
  "open_questions": []
}
```
