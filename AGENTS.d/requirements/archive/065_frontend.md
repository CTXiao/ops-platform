<!--
status: done
owner: lead
batch: B45
labels: frontend,objects,registry,discovery
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-23
thread: 052
depends: —
scope: project/core/frontend,AGENTS.d/rules/workspace/project/core/frontend
source: human 2026-12-23：完成所有，前端页面
design: —
-->

# 前端对象与注册表页

## 时间线

### R1 · 2026-12-23 13:55 · human

**原始表达（逐字）**

> 补充：
> - 从实际使用的流程情况再次分析、设计、思考、检查、考虑

**归纳**

- 背景：R6 的输入见上方原文。
- 目的：事实：采集结果从不写入对象库，对象库恒为空
- 要求：补充：
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human R6：从实际使用流程再次分析",
    "project/core/api/router.go 第 107-161 行：一次请求只跑一个能力一个目标，Attempt=1、MaxAttempts=1",
    "project/core/internal/runtime/capability.go 第 129-152 行：只置 success 或 failed，partial 从未使用",
    "project/modules/server/children/bmc/backend/associate.go 第 59-64 行：要求两端 asset 已存在",
    "全仓检索 UpsertAsset：仅实现与测试，无任何能力调用",
    "project/core/api/router.go 第 54-59 行：无对象、关联、artifact 接口"
  ],
  "judgement": [
    "事实：采集结果从不写入对象库，对象库恒为空",
    "事实：associate 依赖已存在的 asset，形成死锁",
    "事实：asset 无外部身份键，重复采集无法幂等",
    "事实：运维看不到对象，只能看执行记录",
    "推断：配方文本化不是当前最紧的断点，入库与身份才是"
  ],
  "impact": [
    "project/core/internal/store",
    "project/core/api/router.go",
    "project/modules/server/children/bmc/backend",
    "project/modules/os/backend",
    "project/modules/service/children/mysql/backend"
  ],
  "open": [
    "先做入库还是先做配方",
    "身份键取哪些字段",
    "emit 段放配方还是 manifest"
  ]
}
```

### R2 · 2026-12-23 14:04 · human

**原始表达（逐字）**

> 确认

**归纳**

- 背景：R7 的输入见上方原文。
- 目的：事实：human 已确认卡序与 emit 归属
- 要求：确认
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human R7：确认上一轮的两个待定项",
    "上一轮建议：052 先做对象落库与身份，053 再做配方",
    "上一轮建议：emit 段放配方，因为字段映射与命令强相关"
  ],
  "judgement": [
    "事实：human 已确认卡序与 emit 归属",
    "事实：052 的范围是身份键、幂等入库、只读对象接口",
    "推断：配方与原始输出留到 053，052 不阻塞"
  ],
  "impact": [
    "AGENTS.d/requirements/052_objectidentity.md",
    "project/core/internal/store",
    "project/core/api",
    "project/modules/server/children/bmc",
    "project/modules/os",
    "project/modules/service/children/mysql"
  ],
  "open": []
}
```

### R3 · 2026-12-23 14:17 · human

**原始表达（逐字）**

> 继续

**归纳**

- 背景：R6 的输入见原文。
- 目的：事实：需要配方信封、引擎、构建校验与 bmc 迁移
- 要求：继续
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human R6：继续",
    "052 已推送 1622afb"
  ],
  "judgement": [
    "事实：需要配方信封、引擎、构建校验与 bmc 迁移",
    "推断：先做 exec 与 kv/table 解析，谓词与 emit 同批"
  ],
  "impact": [
    "project/core/internal/recipe",
    "project/core/internal/build",
    "project/modules/server/children/bmc"
  ],
  "open": []
}
```

### R4 · 2026-12-23 15:22 · human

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

### R5 · 2026-12-23 15:50 · human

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

### R6 · 2026-12-23 16:12 · human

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

### R7 · 2026-12-23 17:05 · human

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

### R8 · 2026-12-23 16:26 · human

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

### R9 · 2026-12-23 19:59 · human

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

### R10 · 2026-12-23 20:50 · human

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

### R11 · 2026-12-23 21:20 · human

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

### R12 · 2026-12-23 21:25 · human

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

## 标准需求卡

```json
{
  "background": [
    "R17：完成所有剩余项。",
    "现状：对象、注册表、时间线、artifact、发现接口均可用，但前端只有执行页。"
  ],
  "purpose": [
    "让运维无需命令行即可查看对象、关系、证据并发起发现。"
  ],
  "goals": [
    "前端增加执行/对象/注册表/发现四个页签。",
    "对象页支持类型过滤、详情、关联与时间线、单对象录入。",
    "注册表页展示对象类型与关系声明。",
    "发现页按场景与 JSON 输入发起执行。",
    "执行页支持按执行 id 查询并下载 artifact。"
  ],
  "non_goals": [
    "不做登录页与角色界面。",
    "不做图表与批量编辑。",
    "不改后端契约。"
  ],
  "hard_constraints": [
    "只调用既有 API，不新增后端字段。",
    "不引入新前端依赖。",
    "构建必须通过 vue-tsc。"
  ],
  "acceptance": [
    "npm run build 通过。",
    "四个页签可切换，接口调用与类型匹配。",
    "gate 通过。"
  ],
  "execution_items": [
    {
      "title": "前端页面与客户端",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "四个页签与 API 客户端完成，构建通过"
    },
    {
      "title": "同步规则",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "frontend 规则更新，consistency 通过"
    },
    {
      "title": "验证与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "npm run build 与 gate 通过"
    }
  ],
  "rounds": [
    {
      "id": "R1",
      "at": "2026-12-23 13:55",
      "actor": "human",
      "summary": "提出细节信息、关系、发现顺序与规则演进四组新需求。"
    },
    {
      "id": "R2",
      "at": "2026-12-23 14:04",
      "actor": "human",
      "summary": "修正：目标清单按需查询，采集逻辑应落成文本。"
    },
    {
      "id": "R3",
      "at": "2026-12-23 14:17",
      "actor": "human",
      "summary": "要求文本跟随模块层级、代码直接调用、格式标准且有扩展区。"
    },
    {
      "id": "R4",
      "at": "2026-12-23 15:22",
      "actor": "human",
      "summary": "追问是否应推广到采集之外，是否独立成通用能力。"
    },
    {
      "id": "R5",
      "at": "2026-12-23 15:50",
      "actor": "human",
      "summary": "质疑拆分过细，追问 rules、checks、fixtures 的定位。"
    },
    {
      "id": "R6",
      "at": "2026-12-23 16:12",
      "actor": "human",
      "summary": "要求从真实使用流程重新分析设计与检查。"
    },
    {
      "id": "R7",
      "at": "2026-12-23 17:05",
      "actor": "human",
      "summary": "确认：先做对象落库与身份，emit 放配方。"
    },
    {
      "id": "R8",
      "at": "2026-12-23 16:26",
      "actor": "human",
      "summary": "开始 053 配方文本化。"
    },
    {
      "id": "R9",
      "at": "2026-12-23 19:59",
      "actor": "human",
      "summary": "继续推进关系注册表与发现顺序。"
    },
    {
      "id": "R10",
      "at": "2026-12-23 20:50",
      "actor": "human",
      "summary": "继续补齐独立管理对象与层级关系。"
    },
    {
      "id": "R11",
      "at": "2026-12-23 21:20",
      "actor": "human",
      "summary": "指出连续建卡丢失前序时间线，要求修正。"
    },
    {
      "id": "R12",
      "at": "2026-12-23 21:25",
      "actor": "human",
      "summary": "要求补齐时间线并继续建卡。"
    }
  ],
  "rejected_options": [
    {
      "option": "引入组件库",
      "why_rejected": "当前只需表格与表单，零依赖足够"
    }
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/project/core/frontend/src/src.md"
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
    "一个 App.vue 四个页签，api.ts 扩展客户端。"
  ],
  "open_questions": []
}
```
