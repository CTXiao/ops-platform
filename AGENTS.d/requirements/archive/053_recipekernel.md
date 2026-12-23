<!--
status: done
owner: lead
batch: B33
labels: recipe,collection,bmc,engine
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-23
depends: —
scope: project/core/api/capabilities,project/core/internal/recipe,project/core/internal/build,project/modules/server/children/bmc,project/core/main.go,AGENTS.d/rules/workspace/project/core,AGENTS.d/rules/workspace/project/modules/server
source: human 2026-12-23：采集逻辑文本化与配方引擎的讨论，052 完成后继续
design: —
-->

# 采集配方与执行引擎

## 时间线

### R1 · 2026-12-23 11:01 · human

**原始表达（逐字）**

> 补充：细节信息的描述可能有点偏差，以采集为例
> - 目标信息可能在数据库，按需筛选即可，不用单独记录
> - 脚本中的采集逻辑会涉及到具体的命令、过滤、判断、筛选、去除噪声等操作，这些似乎可以落地成文本
> - 落地成文本的原因：方便人类看、独立、解耦合、模块化、方便版本更新

**归纳**

- 背景：R1 的输入见原文。
- 目的：事实：文本无人加载，真实逻辑在 Go 里
- 要求：补充：细节信息的描述可能有点偏差，以采集为例
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human R1：命令、过滤、判断、去噪落地成文本",
    "human R1：目标清单按需查询不单独记录",
    "project/modules/server/children/bmc/commands/ipmi.yaml：文本已存在",
    "project/modules/server/children/bmc/backend/ipmi.go 第 99-112 行：命令硬编码"
  ],
  "judgement": [
    "事实：文本无人加载，真实逻辑在 Go 里",
    "事实：过滤与命令强相关，应同文件",
    "推断：需要执行基质而不是更多文件"
  ],
  "impact": [
    "project/modules/**/commands",
    "project/core/api/capabilities"
  ],
  "open": [
    "格式是声明式还是脚本"
  ]
}
```

### R2 · 2026-12-23 11:14 · human

**原始表达（逐字）**

> 补充：
> - 我希望，这个文件是跟随模块所在层级的
> - 代码中是直接调用的，而不是摆设
> - 格式尽量标准化，但不限制特性部分
> - 保证独立行、解耦合、高内聚、唯一性等等
> - 名称尽量副歌规则要求

**归纳**

- 背景：R2 的输入见原文。
- 目的：事实：commands 目录未在 manifest 声明，构建期不可见
- 要求：补充：
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human R2：跟随模块层级、代码直接调用",
    "human R2：格式标准化但不限制特性",
    "human R2：独立、解耦、高内聚、唯一性",
    "project/core/internal/build/types.go 第 22 行：entryKeys 不含 commands"
  ],
  "judgement": [
    "事实：commands 目录未在 manifest 声明，构建期不可见",
    "推断：需要声明、校验、加载三段接线"
  ],
  "impact": [
    "project/core/internal/build/types.go",
    "project/core/internal/build/validate.go",
    "project/core/api/capabilities/capabilities.go"
  ],
  "open": [
    "一能力一份还是整模块一份"
  ]
}
```

### R3 · 2026-12-23 11:26 · human

**原始表达（逐字）**

> 问：
> - commands里面应该就包含过滤、等操作吧，拆开来是不是太细致了？
> - rules是针对采集吗？还是其他场景？
> - checks的存在，不懂
> - fixture是开发阶段检查，不是运行态的是嘛？

**归纳**

- 背景：R3 的输入见原文。
- 目的：事实：checks 与 rules 谓词相同，仅结果动作不同
- 要求：问：
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human R3：commands 应包含过滤",
    "human R3：rules 是否只针对采集",
    "human R3：checks 不懂",
    "human R3：fixtures 是否仅开发期",
    "project/core/internal/build/fixtures.go 第 30-34 行：只校验样例存在"
  ],
  "judgement": [
    "事实：checks 与 rules 谓词相同，仅结果动作不同",
    "事实：fixtures 只在构建期读取",
    "推断：配方应自包含，fixtures 可作桩输出测试"
  ],
  "impact": [
    "project/modules/**/rules",
    "project/modules/**/checks",
    "project/core/internal/build/fixtures.go"
  ],
  "open": [
    "是否删 checks 目录"
  ]
}
```

### R4 · 2026-12-23 13:55 · human

**原始表达（逐字）**

> 补充：
> - 从实际使用的流程情况再次分析、设计、思考、检查、考虑

**归纳**

- 背景：R4 的输入见原文。
- 目的：事实：配方不是最紧断点，落库才是
- 要求：补充：
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human R4：从实际使用流程复核",
    "全仓无 UpsertAsset 调用",
    "project/core/api/router.go 第 107-161 行：一次一个能力一个目标"
  ],
  "judgement": [
    "事实：配方不是最紧断点，落库才是",
    "事实：落库已在 052 完成",
    "推断：现在可以安全做配方"
  ],
  "impact": [
    "project/core/internal/store",
    "project/modules/server/children/bmc"
  ],
  "open": [
    "emit 放配方还是 manifest"
  ]
}
```

### R5 · 2026-12-23 14:04 · human

**原始表达（逐字）**

> 确认

**归纳**

- 背景：R5 的输入见原文。
- 目的：事实：052 已完成并归档
- 要求：确认
- 约束：以卡头 scope 与 hard_constraints 为准。

**AI 分析**

```json
{
  "basis": [
    "human R5：确认卡序与 emit 归属"
  ],
  "judgement": [
    "事实：052 已完成并归档",
    "推断：053 可以开始"
  ],
  "impact": [
    "AGENTS.d/requirements/archive/052_objectidentity.md"
  ],
  "open": []
}
```

### R6 · 2026-12-23 14:17 · human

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

## 标准需求卡

```json
{
  "background": [
    "R1：采集命令与去噪应落地成文本，命令内过滤不拆文件。",
    "R2：文本跟随模块层级，代码直接加载，标准骨架加自由扩展。",
    "R3：commands 自包含；rules 是判定；checks 与 rules 重复；fixtures 只在构建期。",
    "R4-R5：先落库再配方，052 已完成对象身份与幂等入库。",
    "现状：13 个 YAML 无人加载，go.mod 无 YAML 依赖，bmc 命令与解析硬编码在 Go。"
  ],
  "purpose": [
    "让采集逻辑成为可读、可版本化的文本，并由代码真实执行，替换硬编码。",
    "用一个信封承载多阶段，避免每加一个阶段再造一套方言。"
  ],
  "goals": [
    "定义 recipe/v1 信封：spec、id、version、inputs、steps、emit、extension。",
    "实现执行引擎：模板替换、命令执行、kv/table 解析、strip、drop、emit 落对象。",
    "bmc inventory 改为加载 commands 配方，删除硬编码命令与解析。",
    "构建期校验：commands 文件与能力一一对应，信封字段合法。",
    "配方可用桩输出离线测试，不依赖真机。"
  ],
  "non_goals": [
    "不做完整表达式语言，谓词只支持 equals/in/empty。",
    "不做 rules 与 checks 的统一迁移。",
    "不做 workflow 执行器与编排。",
    "不做热加载，启动时加载。",
    "不做原始输出 artifact 落盘，留 054。"
  ],
  "hard_constraints": [
    "引擎代码不得出现厂商名、命令字符串或字段名。",
    "配方不得引用其他配方，不得含分支、循环与跳转。",
    "未登记的 spec 版本或未知键（extension 外）必须拒绝启动。",
    "身份为空时不得写对象，沿用 052 的约束。",
    "commands 目录未在 manifest 声明的模块，不得被加载。"
  ],
  "acceptance": [
    "bmc inventory 执行时不再出现硬编码命令，命令全部来自 commands 文件。",
    "同一配方用桩输出可离线解析出 manufacturer、product、serial、sensors。",
    "删除 commands 文件后构建失败并指出缺失能力。",
    "未知 spec 或未知顶层键时构建失败。",
    "cd project && go test ./... 通过，python project/core/internal/build/check/consistency.py 通过。"
  ],
  "execution_items": [
    {
      "title": "recipe 信封与引擎",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "加载、模板、执行、kv/table 解析、strip/drop、emit 均有单测"
    },
    {
      "title": "构建期声明与校验",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "entries.commands 生效；文件与能力一一对应；非法信封构建失败"
    },
    {
      "title": "bmc 迁移到配方",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "命令与解析全部来自 YAML，硬编码删除，原有字段不丢"
    },
    {
      "title": "同步规则",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "commands 与 backend 规则同次更新，consistency 通过"
    },
    {
      "title": "验证与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "go test 与 gate 通过，桩输出离线测试有实际输出"
    }
  ],
  "rounds": [
    {
      "id": "R1",
      "at": "2026-12-23 11:01",
      "actor": "human",
      "summary": "采集逻辑应落地成文本，命令内的过滤不单独拆。"
    },
    {
      "id": "R2",
      "at": "2026-12-23 11:14",
      "actor": "human",
      "summary": "文本跟随模块层级、代码直接调用、标准骨架加自由扩展。"
    },
    {
      "id": "R3",
      "at": "2026-12-23 11:26",
      "actor": "human",
      "summary": "commands 自包含过滤；rules 是判定；checks 并入 rules；fixtures 升级为离线测试。"
    },
    {
      "id": "R4",
      "at": "2026-12-23 13:55",
      "actor": "human",
      "summary": "按真实流程复核，确认先落库再配方。"
    },
    {
      "id": "R5",
      "at": "2026-12-23 14:04",
      "actor": "human",
      "summary": "确认先落库后配方，emit 放配方。"
    },
    {
      "id": "R6",
      "at": "2026-12-23 14:17",
      "actor": "human",
      "summary": "开始 053 配方文本化。"
    }
  ],
  "rejected_options": [
    {
      "option": "用 JSON 代替 YAML",
      "why_rejected": "人类可读性差，现有文本资产已是 YAML"
    },
    {
      "option": "引入完整表达式语言",
      "why_rejected": "超出本卡范围，先支持 equals/in/empty 三种谓词"
    },
    {
      "option": "把配方编译进二进制",
      "why_rejected": "改配方需重编，违背版本更新诉求"
    }
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/project/modules/server/children/bmc/commands/commands.md",
    "AGENTS.d/rules/workspace/project/modules/server/children/bmc/backend/backend.md",
    "AGENTS.d/rules/workspace/project/core/internal/recipe/recipe.md",
    "AGENTS.d/rules/workspace/project/core/api/capabilities/capabilities.md"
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
    "先实现引擎与信封校验，再接 bmc，最后加构建期映射校验。",
    "加载路径由模块目录解析器提供，启动时读文件，不做 embed。",
    "谓词只保留 equals/in/empty，复杂判断留到后续卡。"
  ],
  "open_questions": []
}
```
