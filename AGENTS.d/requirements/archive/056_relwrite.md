<!--
status: done
owner: lead
batch: B36
labels: relation,validation,timeline
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-23
thread: 052
depends: —
scope: project/core/internal/store,project/core/api/storage,project/core/api,project/core/main.go,AGENTS.d/rules/workspace
source: human 2026-12-23：关系写入校验与连续卡时间线
design: —
-->

# 关系写入校验与连续卡时间线

## 时间线

### R1 · 2026-12-23 10:23 · human



**原始表达（逐字）**

> # 新需求讨论，细节信息的存储与展示：
> - 对于模块中涉及到采集、分析的操作可能依赖：目标信息清单、原始信息、判断过滤条件等。
> - 信息要能被文件记录、能被前端展示，必须要和模块和执行操作、执行结果关联
> - 这些条件也可能是节点命名规则、配置规则、参数要求等等
> # 新需求讨论，关系问题：
> - 模块、子模块、跨模块之间的关系，在底层数据库新创建表？还是更合适的方式符合？
> - 模块之间应该是确定的关系，不是推导出来的关系
> - 层级、深度、广度、维度是随着开发过程扩展演化的
> - 不同对象之间的关系，其实都一样（a运行在b上，就是b承载a）（c上的接口d，就是d运行在c上）只是叫法不一样，这样似乎更好理解
> # 新需求讨论，顺序问题：
> - 发现顺序是一个很重要的点，需要针对所有发现流程，不仅是服务器、网络设备、包括后续任何子对象的落实，都应该是这个原则，这个规则
> - 对于集群和服务的关系，要从发现过程去推演（其他关系也是）
> - 网路设备的细节采集、分析、整理、展示，是个复杂的工作，后续会有相关的规则文件说明提供，暂时不提供
> - 项目、省份信息、客户信息、项目人员信息。再往上可能还有其他，也是独立的管理对象
> - 机房位置、主机机架信息这些是独立的管理对象
> # 规则演进的再次强调
> - 规则是不断演进的。
> - 演进的过程、开发的过程要：检查独立性、高内聚、低耦合、模块化，不断演进，规则化，等等特性是否符合
> - 需求实现过程要同步更新rules里面的要求
> # 其他后期补充
> - 最终会有现网环境给提供去看，目前先不提供环境

**归纳**

- 背景：R1 的输入见上方原文。
- 目的：事实：对象模型只覆盖 k8s 与服务器的固定列，项目、省份、客户、机房、机架无落点
- 要求：# 新需求讨论，细节信息的存储与展示：
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human R1：细节信息需文件记录、前端展示，并与模块、执行操作、执行结果关联",
    "human R1：模块关系应为确定关系，层级随开发演化",
    "human R1：发现顺序适用于所有发现流程",
    "project/core/internal/store/schema/001_init.sql 第 63-121 行：已有 artifact、asset、association 三张表",
    "project/core/internal/store/schema/001_init.sql 第 107-119 行：association.kind 无约束，仅凭 UNIQUE 去重",
    "project/modules/server/children/bmc/commands/ipmi.yaml 等 13 个 YAML：存在但无代码读取"
  ],
  "judgement": [
    "事实：对象模型只覆盖 k8s 与服务器的固定列，项目、省份、客户、机房、机架无落点",
    "事实：关系表已存在，规则也写明只有一种有向边形态",
    "推断：模块关系属于构建期结构，不应入库；对象关系属于运行期事实，继续用 association",
    "推断：发现顺序目前只有规则文字，无注册表字段与执行落点"
  ],
  "impact": [
    "project/core/internal/store/schema/001_init.sql",
    "project/core/api/storage/storage.go",
    "AGENTS.d/rules/workspace/project/core/internal/store/association.md",
    "AGENTS.d/rules/workspace/project/modules/discovery.md"
  ],
  "open": [
    "属性与证据落在现有表还是新增表",
    "模块关系是否入数据库",
    "发现顺序的登记位置"
  ]
}
```

### R2 · 2026-12-23 11:01 · human



**原始表达（逐字）**

> 补充：细节信息的描述可能有点偏差，以采集为例
> - 目标信息可能在数据库，按需筛选即可，不用单独记录
> - 脚本中的采集逻辑会涉及到具体的命令、过滤、判断、筛选、去除噪声等操作，这些似乎可以落地成文本
> - 落地成文本的原因：方便人类看、独立、解耦合、模块化、方便版本更新

**归纳**

- 背景：R2 的输入见上方原文。
- 目的：事实：上一轮把目标清单当作 artifact 记录属于过度设计，应撤回
- 要求：补充：细节信息的描述可能有点偏差，以采集为例
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human R2：目标信息在数据库按需筛选，不单独记录",
    "human R2：命令、过滤、判断、筛选、去噪应落地成文本",
    "human R2：文本化的理由是可读、独立、解耦、模块化、可版本更新"
  ],
  "judgement": [
    "事实：上一轮把目标清单当作 artifact 记录属于过度设计，应撤回",
    "事实：仓库已有 commands、rules、checks 三类 YAML，但全部未被加载",
    "推断：真正缺的是执行基质，不是文件格式"
  ],
  "impact": [
    "project/modules/**/commands、rules、checks",
    "project/core/internal/build/validate.go",
    "project/core/api/capabilities/capabilities.go"
  ],
  "open": [
    "文本格式采用声明式还是脚本",
    "命令执行位置是本地还是目标机"
  ]
}
```

### R3 · 2026-12-23 11:14 · human



**原始表达（逐字）**

> 补充：
> - 我希望，这个文件是跟随模块所在层级的
> - 代码中是直接调用的，而不是摆设
> - 格式尽量标准化，但不限制特性部分
> - 保证独立行、解耦合、高内聚、唯一性等等
> - 名称尽量副歌规则要求

**归纳**

- 背景：R3 的输入见上方原文。
- 目的：事实：现有目录未在 manifest 声明，构建期不可见
- 要求：补充：
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human R3：文件跟随模块所在层级",
    "human R3：代码中直接调用，不能是摆设",
    "human R3：格式尽量标准化，不限制特性部分",
    "human R3：保证独立、解耦、高内聚、唯一性",
    "project/core/internal/build/types.go 第 22 行：entryKeys 不含 commands、rules、checks"
  ],
  "judgement": [
    "事实：现有目录未在 manifest 声明，构建期不可见",
    "事实：go.mod 无 YAML 解析依赖，运行期不会加载任何 YAML",
    "推断：需要声明、校验、加载三段接线，缺一不可"
  ],
  "impact": [
    "project/core/internal/build/types.go",
    "project/core/internal/build/validate.go",
    "project/core/api/capabilities/capabilities.go",
    "project/modules/**/module.json"
  ],
  "open": [
    "一能力一份还是整模块一份",
    "启动加载还是热加载"
  ]
}
```

### R4 · 2026-12-23 11:20 · human



**原始表达（逐字）**

> 继续思考：
> 我举得例子其实都只是采集的角度，其他角度会使用吗？需要考虑吗？需要优化吗？需要独立出来吗？

**归纳**

- 背景：R4 的输入见上方原文。
- 目的：事实：平台已有 workflow、commands、rules、checks 四套文本方言，全部不执行
- 要求：继续思考：
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human R4：例子只是采集角度，追问其他角度是否需要",
    "project/orchestrations/k8s/children/certreplace/workflow.yaml：编排文本已存在",
    "project/core/internal/registry/loader.go 第 150 行：只记录 workflow 路径，不解析",
    "project/modules/server/children/bmc/rules/filter.yaml 与 associate.yaml：两种不同的 match 语法"
  ],
  "judgement": [
    "事实：平台已有 workflow、commands、rules、checks 四套文本方言，全部不执行",
    "事实：rules 下四个文件语法互不兼容",
    "推断：应统一为执行配方与判定规则两种，编排单独一层"
  ],
  "impact": [
    "project/orchestrations",
    "project/modules/**/rules",
    "project/core/internal/registry"
  ],
  "open": [
    "配方与编排的边界",
    "谓词语法如何统一"
  ]
}
```

### R5 · 2026-12-23 11:26 · human



**原始表达（逐字）**

> 问：
> - commands里面应该就包含过滤、等操作吧，拆开来是不是太细致了？
> - rules是针对采集吗？还是其他场景？
> - checks的存在，不懂
> - fixture是开发阶段检查，不是运行态的是嘛？

**归纳**

- 背景：R5 的输入见上方原文。
- 目的：事实：采集内去噪与命令强相关，拆到 rules 没有独立价值
- 要求：问：
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human R5：commands 应包含过滤，拆开过细",
    "human R5：rules 是否只针对采集",
    "human R5：checks 的存在意义不明",
    "human R5：fixtures 是否只是开发期检查",
    "project/core/internal/build/fixtures.go 第 30-34 行：只校验能力有样例，不校验内容",
    "project/modules/server/children/bmc/fixtures.json：样例均为空 input"
  ],
  "judgement": [
    "事实：采集内去噪与命令强相关，拆到 rules 没有独立价值",
    "事实：rules 是采集下游的判定，不是采集的一部分",
    "事实：checks 与 rules 谓词相同，仅结果动作不同",
    "事实：fixtures 只在构建期读取，不参与运行",
    "推断：checks 应并入 rules 的 fail/warn 结果，fixtures 应升级为离线单测"
  ],
  "impact": [
    "project/modules/**/rules",
    "project/modules/**/checks",
    "project/core/internal/build/fixtures.go"
  ],
  "open": [
    "是否删除 checks 目录",
    "fixture 是否升级为桩输出加期望"
  ]
}
```

### R6 · 2026-12-23 13:55 · human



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

### R7 · 2026-12-23 14:04 · human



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

### R8 · 2026-12-23 14:17 · human

**原始表达（逐字）**

> 继续

**归纳**

- 背景：线程继续推进。
- 目的：开始 053 配方文本化。
- 要求：按已确认的方案实施。
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human：继续",
    "052 已完成并推送"
  ],
  "judgement": [
    "事实：配方是下一片"
  ],
  "impact": [
    "recipe 引擎"
  ],
  "open": []
}
```

### R9 · 2026-12-23 15:22 · human

**原始表达（逐字）**

> 继续

**归纳**

- 背景：线程继续推进。
- 目的：开始 054 关系注册表。
- 要求：按已确认的方案实施。
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human：继续",
    "053 已完成"
  ],
  "judgement": [
    "事实：类型与关系需声明"
  ],
  "impact": [
    "manifest 注册表"
  ],
  "open": []
}
```

### R10 · 2026-12-23 15:50 · human

**原始表达（逐字）**

> 继续

**归纳**

- 背景：线程继续推进。
- 目的：开始 055 组织与位置对象。
- 要求：按已确认的方案实施。
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human：继续",
    "054 已完成"
  ],
  "judgement": [
    "事实：独立管理对象尚未建模"
  ],
  "impact": [
    "org、facility 模块"
  ],
  "open": []
}
```

### R11 · 2026-12-23 16:12 · human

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

## 标准需求卡

```json
{
  "background": [
    "R1-R7：细节信息、采集配方、对象落库与身份的完整讨论，已由 052、053 完成。",
    "R8-R10：配方、关系注册表、组织与位置对象依次落地。",
    "R11：发现连续建卡丢失前序时间线，要求修正。",
    "现状：association.kind 仍是自由字符串，声明的关系未接到写入路径。"
  ],
  "purpose": [
    "让声明的关系真正约束写入，未登记的三元组直接拒绝。",
    "让连续卡自带完整时间线，新会话不依赖翻旧卡。"
  ],
  "goals": [
    "card.md 增加连续卡规则：thread 指针、复制前序轮次、重新编号。",
    "association 写入前按注册表校验 (source_type,target_type,semantics)。",
    "已声明 discovery 的关系，把 scenario 与 order 写入证据。",
    "未登记的关联写入返回明确错误，不静默放行。"
  ],
  "non_goals": [
    "不实现发现执行器与 stage 生成。",
    "不回溯改写已归档的 053-055。",
    "不新增关系表或图存储。",
    "不改 association 的存储形态。"
  ],
  "hard_constraints": [
    "校验只读注册表，不复制关系清单到代码。",
    "错误必须指出 source/target/semantics 三元组。",
    "已登记关系不得因校验被拒绝。",
    "连续卡时间线必须逐字复制，不得摘要替代。"
  ],
  "acceptance": [
    "未登记三元组写入返回错误，测试覆盖。",
    "已登记三元组写入成功，证据含 scenario 与 order，测试覆盖。",
    "card.md 连续卡规则生效，056 卡时间线包含 R1-R11。",
    "gate 通过。"
  ],
  "execution_items": [
    {
      "title": "连续卡规则与本文时间线",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "card.md 有连续卡条款，056 卡时间线为 R1-R11 且与 rounds 一致"
    },
    {
      "title": "关联写入校验",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "未登记三元组被拒，已登记成功，测试覆盖"
    },
    {
      "title": "发现证据写入",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "声明了 discovery 的关系写入 scenario 与 order"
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
      "at": "2026-12-23 10:23",
      "actor": "human",
      "summary": "提出细节信息、关系、发现顺序与规则演进四组新需求。"
    },
    {
      "id": "R2",
      "at": "2026-12-23 11:01",
      "actor": "human",
      "summary": "修正：目标清单按需查询，采集逻辑应落成文本。"
    },
    {
      "id": "R3",
      "at": "2026-12-23 11:14",
      "actor": "human",
      "summary": "要求文本跟随模块层级、代码直接调用、格式标准且有扩展区。"
    },
    {
      "id": "R4",
      "at": "2026-12-23 11:20",
      "actor": "human",
      "summary": "追问是否应推广到采集之外，是否独立成通用能力。"
    },
    {
      "id": "R5",
      "at": "2026-12-23 11:26",
      "actor": "human",
      "summary": "质疑拆分过细，追问 rules、checks、fixtures 的定位。"
    },
    {
      "id": "R6",
      "at": "2026-12-23 13:55",
      "actor": "human",
      "summary": "要求从真实使用流程重新分析设计与检查。"
    },
    {
      "id": "R7",
      "at": "2026-12-23 14:04",
      "actor": "human",
      "summary": "确认：先做对象落库与身份，emit 放配方。"
    },
    {
      "id": "R8",
      "at": "2026-12-23 14:17",
      "actor": "human",
      "summary": "开始 053 配方文本化。"
    },
    {
      "id": "R9",
      "at": "2026-12-23 15:22",
      "actor": "human",
      "summary": "开始 054 关系注册表。"
    },
    {
      "id": "R10",
      "at": "2026-12-23 15:50",
      "actor": "human",
      "summary": "开始 055 组织与位置对象。"
    },
    {
      "id": "R11",
      "at": "2026-12-23 16:12",
      "actor": "human",
      "summary": "指出连续建卡丢失前序时间线，要求修正。"
    }
  ],
  "rejected_options": [
    {
      "option": "只给连续卡写 thread 指针不复制轮次",
      "why_rejected": "新会话仍需翻旧卡，违背卡独立可读"
    },
    {
      "option": "在代码里硬编码允许的关系清单",
      "why_rejected": "注册表会漂移，声明失去意义"
    }
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/requirement/card.md",
    "AGENTS.d/rules/workspace/project/core/internal/store/association.md",
    "AGENTS.d/rules/workspace/project/core/api/storage/storage.md"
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
    "先落连续卡规则与本文时间线，再实现存储装饰器，最后接 main。"
  ],
  "open_questions": []
}
```
