<!--
status: done
owner: lead
batch: B48
labels: timeline,bugfix,store
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-23
thread: 052
depends: —
scope: project/core/internal/store,project/core/internal/build/check,AGENTS.d/rules/workspace/project/core/internal/store,AGENTS.d/rules/workspace/project/core/internal/build/check
source: human 2026-12-23：本地起服务查看，暴露时间线归属缺陷
design: —
-->

# 时间线归属修复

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

### R2 · 2026-12-23 15:50 · human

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

### R3 · 2026-12-23 16:12 · human

**原始表达（逐字）**

> 继续
> 补充：一个一个创建，似乎时间线是缺失的

**归纳**

- 背景：线程继续推进。
- 目的：指出连续建卡丢失前序时间线，要求修正。
- 要求：按已确认的方案实施。
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human：一个一个创建，时间线缺失",
    "053/054/055 每张卡只有一轮“继续”，未携带 052 的讨论",
    "card.md 要求卡能让新会话独立还原讨论"
  ],
  "judgement": [
    "事实：连续卡各自重编号，前序轮次未复制，时间线断裂",
    "推断：应改为连续卡携带线程全部轮次，并在建卡时复制"
  ],
  "impact": [
    "AGENTS.d/rules/workspace/requirement/card.md",
    "AGENTS.d/requirements/056_relwrite.md"
  ],
  "open": [
    "是否回溯改写已归档的 053-055"
  ]
}
```

### R4 · 2026-12-23 17:05 · human

**原始表达（逐字）**

> 1、彻底补齐时间线
> 2、如果条件满足，继续创建需求卡

**归纳**

- 背景：连续卡时间线已补齐。
- 目的：继续建设对象与关系的变更历史。
- 要求：条件满足时继续建卡。
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human：彻底补齐时间线，条件满足时继续建卡",
    "053-055 已按连续卡规则补录为 R1-R8/R9/R10",
    "052-056 已覆盖对象、配方、注册表、组织、关系校验"
  ],
  "judgement": [
    "事实：时间线缺口已按线程补齐",
    "事实：对象与关系仍只有当前值，没有变更历史",
    "推断：下一张应做对象与关系时间线"
  ],
  "impact": [
    "project/core/internal/store",
    "project/core/api",
    "AGENTS.d/rules/workspace/project/core"
  ],
  "open": []
}
```

### R5 · 2026-12-23 16:26 · human

**原始表达（逐字）**

> 全部实现

**归纳**

- 背景：057 已完成。
- 目的：继续实现发现执行器。
- 要求：按声明顺序生成并执行 stage。
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human：全部实现",
    "057 已完成并推送",
    "relations[].discovery 已有 scenario/order，无 capability 与执行器"
  ],
  "judgement": [
    "事实：发现顺序可声明但不可执行",
    "推断：给步骤绑定 capability，按 order 生成 stage 顺序执行"
  ],
  "impact": [
    "project/core/internal/build",
    "project/core/internal/runtime",
    "project/core/api",
    "project/modules/os/module.json"
  ],
  "open": []
}
```

### R6 · 2026-12-23 19:59 · human

**原始表达（逐字）**

> 继续

**归纳**

- 背景：057-059 已完成。
- 目的：让采集原始输出可追溯。
- 要求：每步落盘并登记。
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human：继续",
    "配方执行丢弃原始输出",
    "artifact 表存在但无写入方"
  ],
  "judgement": [
    "事实：信息要能被文件记录，当前只有摘要",
    "推断：配方每步落原始文件并登记 artifact"
  ],
  "impact": [
    "capabilities.Deps",
    "api/recipe",
    "internal/store",
    "main"
  ],
  "open": []
}
```

### R7 · 2026-12-23 20:50 · human

**原始表达（逐字）**

> 继续（可以并发）

**归纳**

- 背景：060 已完成。
- 目的：让 artifact 可查询可下载。
- 要求：列表与文件下载。
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human：继续，可以并发",
    "060 已落盘 artifact，无查询接口"
  ],
  "judgement": [
    "事实：文件存在但不可发现",
    "推断：补列表与下载接口"
  ],
  "impact": [
    "internal/store",
    "api"
  ],
  "open": []
}
```

### R8 · 2026-12-23 21:20 · human

**原始表达（逐字）**

> 继续
> 一次做的太少了，可以按顺序连着做吗？或者，其在一个需求卡里面

**归纳**

- 背景：061 已完成。
- 目的：把 os 与 mysql 一起配方化。
- 要求：扩大单卡范围，连续完成。
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human：一次做得太少，要求连着做或合并到一张卡",
    "os/mysql 仍是原生 Go，未落 artifact",
    "recipe 解析器缺 env/text"
  ],
  "judgement": [
    "事实：两张采集能力未配方化",
    "推断：合并为一张卡，扩解析器并迁移两个模块"
  ],
  "impact": [
    "api/recipe",
    "modules/os",
    "modules/service/children/mysql"
  ],
  "open": []
}
```

### R9 · 2026-12-23 21:25 · human

**原始表达（逐字）**

> 完成所有

**归纳**

- 背景：062 已完成。
- 目的：清理过期 artifact。
- 要求：保留失败执行的证据。
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human：完成所有",
    "artifact 只增不减",
    "规则已定热/温/冷保留"
  ],
  "judgement": [
    "事实：缺清理任务",
    "推断：先做按龄清理并保留失败证据"
  ],
  "impact": [
    "internal/store",
    "main"
  ],
  "open": []
}
```

### R10 · 2026-12-23 21:34 · human

**原始表达（逐字）**

> 本地其服务，我俩查看

**归纳**

- 背景：067 已完成。
- 目的：起本地服务共同查看页面。
- 要求：演示数据可用、时间线可读。
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human：本地起服务，一起查看",
    "运行后发现 server 时间线为空",
    "log_entry 中有 object_id 为空的记录"
  ],
  "judgement": [
    "事实：大写身份键创建时 after 查找失败，object_id 落空",
    "事实：关联事件记为 association 类型，不属于任一对象时间线",
    "推断：身份比较应忽略大小写，关联事件应归属两端对象的类型"
  ],
  "impact": [
    "internal/store/timeline.go"
  ],
  "open": []
}
```

## 标准需求卡

```json
{
  "background": [
    "R18：本地起服务查看页面。",
    "现象：server 详情时间线为空；log_entry 里存在 object_id 为空的记录。",
    "根因一：创建时身份大写，内部规范化成小写，回查不匹配。",
    "根因二：关联事件统一记成 association 类型，按对象类型过滤时被排除。"
  ],
  "purpose": [
    "让时间线在大写身份与关联事件下都完整可查。"
  ],
  "goals": [
    "身份回查忽略大小写与空白。",
    "关联事件归属两端对象各自的类型，并记录 source/target 角色。"
  ],
  "non_goals": [
    "不回填历史空 object_id 记录。",
    "不改时间线表结构。"
  ],
  "hard_constraints": [
    "事件仍只落 log_entry。",
    "关联事件必须两端各一条。",
    "已有测试行为变更需同步更新。"
  ],
  "acceptance": [
    "大写身份创建后时间线能查到 created 事件，测试覆盖。",
    "关联写入后目标对象时间线含 role=target 的 association 事件，测试覆盖。",
    "gate 通过。"
  ],
  "execution_items": [
    {
      "title": "时间线归属修复",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "身份忽略大小写，关联事件归属对象类型，测试覆盖"
    },
    {
      "title": "验证与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "go test 与 gate 通过"
    }
  ],
  "rounds": [
    {
      "id": "R1",
      "at": "2026-12-23 15:22",
      "actor": "human",
      "summary": "提出细节信息、关系、发现顺序与规则演进四组新需求。"
    },
    {
      "id": "R2",
      "at": "2026-12-23 15:50",
      "actor": "human",
      "summary": "修正：目标清单按需查询，采集逻辑应落成文本。"
    },
    {
      "id": "R3",
      "at": "2026-12-23 16:12",
      "actor": "human",
      "summary": "要求文本跟随模块层级、代码直接调用、格式标准且有扩展区。"
    },
    {
      "id": "R4",
      "at": "2026-12-23 17:05",
      "actor": "human",
      "summary": "追问是否应推广到采集之外，是否独立成通用能力。"
    },
    {
      "id": "R5",
      "at": "2026-12-23 16:26",
      "actor": "human",
      "summary": "质疑拆分过细，追问 rules、checks、fixtures 的定位。"
    },
    {
      "id": "R6",
      "at": "2026-12-23 19:59",
      "actor": "human",
      "summary": "要求从真实使用流程重新分析设计与检查。"
    },
    {
      "id": "R7",
      "at": "2026-12-23 20:50",
      "actor": "human",
      "summary": "确认：先做对象落库与身份，emit 放配方。"
    },
    {
      "id": "R8",
      "at": "2026-12-23 21:20",
      "actor": "human",
      "summary": "开始 053 配方文本化。"
    },
    {
      "id": "R9",
      "at": "2026-12-23 21:25",
      "actor": "human",
      "summary": "继续推进关系注册表与发现顺序。"
    },
    {
      "id": "R10",
      "at": "2026-12-23 21:34",
      "actor": "human",
      "summary": "起服务查看时发现时间线归属缺陷。"
    }
  ],
  "rejected_options": [
    {
      "option": "只在 API 层转小写",
      "why_rejected": "能力与配方写入同样会触发，必须在存储层统一"
    }
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/project/core/internal/store/association.md"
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
    "修复存储层并更新测试。"
  ],
  "open_questions": []
}
```
