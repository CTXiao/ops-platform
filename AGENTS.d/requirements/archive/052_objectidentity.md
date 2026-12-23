<!--
status: done
owner: lead
batch: B32
labels: storage,object,identity,api
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-23
depends: —
scope: project/core/api,project/core/internal/store,project/modules/server/children/bmc,project/modules/os,project/modules/service/children/mysql,AGENTS.d/rules/workspace/project/core,AGENTS.d/rules/workspace/project/modules
source: human 2026-12-23：细节信息与采集配方的多轮讨论，收敛为先做对象落库与身份
design: —
-->

# 对象落库与身份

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

## 标准需求卡

```json
{
  "background": [
    "R1：细节信息要能文件记录、前端展示，并与模块、执行操作、执行结果关联。",
    "R2：目标清单从库里按需筛选，不单独记录；采集逻辑应落成文本。",
    "R3：文本跟随模块层级、代码直接调用、格式标准且有扩展区。",
    "R4：采集之外还有校验、关联、变更、编排，已有四套文本方言且都不执行。",
    "R5：采集内去噪应留在命令内；checks 与 rules 谓词重复；fixtures 只在构建期。",
    "R6：全仓无任何能力调用 UpsertAsset，associate 依赖已存在的 asset，对象库恒为空。",
    "R6：asset 无外部身份键，重复采集无法幂等；无对象查询接口，运维看不到采集结果。",
    "R7：确认先做对象落库与身份，emit 段放配方。"
  ],
  "purpose": [
    "打通采集到对象库的闭环，让后续配方、关系、编排、展示有数据基础。",
    "用身份键保证重复采集幂等，避免对象库被重复数据污染。"
  ],
  "goals": [
    "asset 增加身份键，按 object_type 与 identity_key 幂等 upsert。",
    "bmc、os、mysql 三个 inventory 能力在成功后写入对应对象。",
    "提供只读对象接口：列表与详情，详情带关联。"
  ],
  "non_goals": [
    "不做配方文本化与执行引擎，见 053。",
    "不做原始输出落盘与 artifact 关联，见 053。",
    "不做关系注册表、发现顺序与独立管理对象，见 054。",
    "不做前端对象页与编辑能力，见 056。",
    "不做批量、重试与编排执行器。"
  ],
  "hard_constraints": [
    "身份键为空时不得写入对象，不得用随机 ID 冒充身份。",
    "同一 object_type 与 identity_key 只能一行，重复采集更新而非新增。",
    "对象写入必须能回指 execution，沿用现有审计与日志。",
    "不新增对象关系表，仍只用 asset 与 association。",
    "已执行的迁移不得修改，只允许追加或列回填。",
    "包内不得出现命令字符串、字段映射以外的业务判断。"
  ],
  "acceptance": [
    "连续两次执行同一 bmc inventory，asset 表仍为一行且 id 不变，go test 断言。",
    "serial 为空的采集不写对象，摘要明确标注未入库，测试覆盖。",
    "GET /api/v1/objects 返回对象列表，支持 type 过滤与 limit 上限。",
    "GET /api/v1/objects/{id} 返回对象与关联，未知 id 返回稳定错误码。",
    "python project/core/internal/build/check/consistency.py 通过。",
    "cd project && go test ./... 通过。"
  ],
  "execution_items": [
    {
      "title": "身份键与幂等 upsert",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "asset 增加 identity_key 与唯一索引；同身份两次 upsert 只留一行且 id 稳定，sqlite 与 memory 测试覆盖"
    },
    {
      "title": "三个 inventory 写入对象",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "bmc 写 server、os 写 os、mysql 写 mysql；身份为空时不写并在摘要说明，测试覆盖"
    },
    {
      "title": "只读对象接口",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "objects 列表与详情可用，详情含关联，未知 id 返回稳定错误码，接口测试覆盖"
    },
    {
      "title": "同步规则并跑一致性",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "store、storage、rest 与三个 backend 规则同次更新，consistency 通过"
    },
    {
      "title": "验证与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "go test 与 gate 全通过，重复采集幂等有实际命令输出为证"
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
    }
  ],
  "rejected_options": [
    {
      "option": "先在配方引擎里顺便实现入库",
      "why_rejected": "身份键缺失时仍会重复入库，且配方尚不存在，闭环会被拖后"
    },
    {
      "option": "用 IP 作为服务器身份",
      "why_rejected": "IP 会变化也会复用，BMC 地址不等于主机地址"
    },
    {
      "option": "新增对象关系表",
      "why_rejected": "association 已覆盖有向边，规则禁止再增关系表"
    },
    {
      "option": "用随机 ID 标识对象",
      "why_rejected": "重复采集无法幂等，历史与关系都会断"
    }
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/project/core/internal/store/schema/schema.md",
    "AGENTS.d/rules/workspace/project/core/internal/store/association.md",
    "AGENTS.d/rules/workspace/project/core/api/storage/storage.md",
    "AGENTS.d/rules/workspace/project/core/api/rest.md",
    "AGENTS.d/rules/workspace/project/modules/server/children/bmc/backend/backend.md",
    "AGENTS.d/rules/workspace/project/modules/os/backend/backend.md",
    "AGENTS.d/rules/workspace/project/modules/service/children/mysql/backend/backend.md"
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
    "先加身份键与唯一索引，再改 upsert 语义，最后接能力与接口。",
    "os 暂按模块声明的 object_types 建独立对象，是否降为服务器属性留 054 决定。",
    "mysql 实例身份用 host:port，asset_id 参与身份留 054 与关系注册表一起定。"
  ],
  "open_questions": [
    "os 是独立对象还是服务器属性，留 054 决定。",
    "mysql 实例身份是否要带 asset_id，留 054 决定。"
  ]
}
```
