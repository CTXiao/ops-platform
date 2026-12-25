<!--
status: done
owner: lead
batch: B49
labels: frontend,contract,rules,build
priority: p0
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-23
depends: —
scope: project/core/internal/build,project/core/api,project/core/internal/registry,project/core/main.go,AGENTS.d/rules/workspace/project/core/frontend,AGENTS.d/rules/workspace/project/core/api,AGENTS.d/rules/workspace/project/core/build.md,AGENTS.d/rules/workspace/project/core/internal/registry,AGENTS.d/rules/workspace/project/layout.md,AGENTS.d/rules/workspace/project/naming.md,AGENTS.d/rules/workspace/project/docs/docs.md,AGENTS.d/rules/workspace/project/modules/inheritance.md,AGENTS.d/rules/workspace/project/modules/docs.md
source: human 2026-12-23：Web 前端整体框架设计，rules 优先
design: —
-->

# 前端契约、规则与内容归位

## 时间线

### R1 · 2026-12-23 21:38 · human

**原始表达（逐字）**

> 新需求讨论：
> - 对web前端的整体框架，需要做一个设计
> - 所见即所得
> - project的各维度、广度、深度、层级，如何展示
> - 静态对象、动态流程，如何展示

**归纳**

- 背景：现有 Web 前端只是四页签演示壳，无法承载 V5 的多视角对象模型与执行模型。
- 目的：设计 Web 前端整体框架，覆盖 WYSIWYG、维度/广度/深度/层级、静态对象与动态流程。
- 要求：给出可落地的框架设计，而不是页面清单。
- 约束：所见即所得、项目多维展示、静态与动态统一表达。

**AI 分析**

```json
{
  "basis": [
    "human R1：提出 Web 前端整体框架、所见即所得、维度/广度/深度/层级、静态对象与动态流程五个问题",
    "project/core/frontend/src/App.vue：四个页签（执行/对象/注册表/发现），单文件壳",
    "project/core/frontend/src/types.ts：Asset、Association、Execution、Stage、Task、Action 已有类型",
    "project/core/api/router.go：已有 objects/associations/executions/discoveries/artifacts 接口，无 /modules 与 /workflows",
    "project/core/internal/build/start.go：start.json 的 frontend 仅为模块 ID 数组",
    "project/modules/org/module.json、facility/module.json：server 同时 belongs_to project 与 located_in rack"
  ],
  "judgement": [
    "事实：当前前端是演示壳，不是框架；四页签无法承载多视角与阶段首页",
    "事实：对象模型支持类型/实例/关系，但没有维度实体；维度只能作为视图概念",
    "事实：模块 frontend/index.md 是 Markdown 说明，不是可执行片段",
    "推断：需要先定内容归位、片段契约与构建收集，再做壳"
  ],
  "impact": [
    "project/core/frontend",
    "project/core/internal/build",
    "project/core/api",
    "AGENTS.d/rules/workspace/project/core/frontend",
    "AGENTS.d/rules/workspace/project/modules/inheritance.md"
  ],
  "open": [
    "所见即所得范围",
    "首屏阶段",
    "维度定义",
    "组件库",
    "关系图规模"
  ]
}
```

### R2 · 2026-12-23 22:02 · human

**原始表达（逐字）**

> # 继续思考
> 问：
> - 当前的目录设计、模块化、独立行、低耦合、高内聚等等特性应该还满足吧？
> - 比如，vue文件还是在管理对象的内部？配置、命令等独立出来？等等还符合吧？
> 补充：
> - 整体的设计很棒
> - 人机交互要简洁高效
> - 人机交互要去掉无用、多余、冗余、干扰操作
> - 命名也要统一
> - 对于关系的表达，不会一张巨大的蜘蛛网什么都看不清，要有效合并、归纳、整理信息
> - 组件库并非不可引用，保持全局统一的风格底蕴
> 答：
> - 所见即所得，是一个全局理念，要做当然是全部
> - 首屏对于不同的阶段是不是也不一样，比如首次、初始化、正式使用（这里补充一下，这个project的使用者有这几种：2、交付结束阶段，跑个命令采集信息，导出；2、运维经理接维项目，部署此工具访问web，每日按需使用；）
> - 维度是个抽象概念，服务器和网络设备是不同维度？也是不同对象；使用层面可能也有不同维度，其实我也不清楚，只是需要你帮我思考。
> - 这个会破坏全局的一些特性和规则吗？需要优化吗？可以分散到各模块对象中标准化吗？
> - 1000足够了，大多数都不到500
> ---
> 最后：
> 对于开发而言，先设计好如何做，再去落地开发具体对象功能
> 如果rules需要更新，也写到需求卡里面，优先更新

**归纳**

- 背景：目录/模块化/前端归属/组件库/维度/规则影响需要确认，交互与命名需要统一。
- 目的：在保持模块化与全局规则的前提下，确定前端壳、模块片段、阶段首页、维度模型与关系降噪。
- 要求：组件库可引但统一风格；交互简洁；关系图不成蜘蛛网；rules 优先更新。
- 约束：WYSIWYG 全局；1000 节点上限；交付与接维两类用户；先设计后开发。

**AI 分析**

```json
{
  "basis": [
    "human R2：追问目录/模块化/独立性/低耦合/高内聚，Vue 是否在对象模块内，配置与命令是否独立；补充交互、命名、关系降噪、组件库；确认 WYSIWYG 全局、阶段首页、维度待思考、1000 节点、rules 优先",
    "AGENTS.d/rules/workspace/project/layout.md：模块固定目录含 frontend/、docs/、config/、commands/",
    "AGENTS.d/rules/workspace/project/naming.md：禁止 dimension/feature/scenario 作为技术实体或目录名",
    "AGENTS.d/rules/workspace/project/core/frontend/src/src.md：四个页签固定、禁止组件库",
    "AGENTS.d/rules/workspace/project/modules/inheritance.md：父提供容器与挂载点，子只填片段"
  ],
  "judgement": [
    "事实：目录模型可保持；需要把 core 壳与 module 片段分层",
    "事实：组件库被现行规则禁止，需改成经包装层允许",
    "事实：dimension 不能成为技术实体，否则违反 naming.md",
    "推断：模块声明 + core 渲染可同时满足高内聚与统一风格"
  ],
  "impact": [
    "AGENTS.d/rules/workspace/project/core/frontend/src/src.md",
    "AGENTS.d/rules/workspace/project/naming.md",
    "AGENTS.d/rules/workspace/project/modules/inheritance.md",
    "project/core/frontend"
  ],
  "open": [
    "模块 Vue 归属",
    "组件库选型",
    "维度模型",
    "关系降噪策略"
  ]
}
```

### R3 · 2026-12-23 22:20 · human

**原始表达（逐字）**

> 继续思考，补充：
> -
>
> > 很多模块的 frontend/index.md
>
> 这个似乎看起来更像是 rules里面的，是嘛？
> - frontend/index.md、docs/index/md 似乎没有人读的东西，人也不会读这里，是rules的。
> - 确实现在moddule里面并没有前端任何有用的代码页面，是ai不习惯，本身就不应该如此吗？或者说还没开始开发呢？
> 拍板：
> 1、好
> 2、接受“标准用描述符、复杂可视化用受控 Vue 逃逸口”，结合我的补充一起思考
> 3、好
> 4、好
> 5、好

**归纳**

- 背景：frontend/index.md 与 docs/index.md 的内容归属不清，模块内没有可执行前端代码。
- 目的：把 UI 声明、稳定约束、人读说明分开，确认描述符 + 受控 Vue 的落地方式。
- 要求：禁止无人读的 Markdown 占位；明确模块前端代码缺失是契约问题还是设计问题。
- 约束：组件库、collect/export、维度模型、P0 范围均已拍板。

**AI 分析**

```json
{
  "basis": [
    "human R3：指出 frontend/index.md 更像 rules；docs/index.md 无人读；模块内没有有用前端代码；拍板组件库、描述符+Vue、collect/export 独立、维度模型、P0 范围",
    "project/modules/server/children/bmc/frontend/index.md：混写展示字段、关联、进度、异常要求",
    "project/modules/server/docs/index.md：一行复述分组模块",
    "AGENTS.d/rules/workspace/project/modules/server/children/bmc/frontend/frontend.md：占位规则",
    "project/core/internal/build/validate.go：只校验 entries.frontend 路径存在，不解析内容",
    "project/core/frontend/vite.config.ts：只构建 core/frontend"
  ],
  "judgement": [
    "事实：frontend/index.md 混合了 UI 声明、稳定约束与人读说明，三类都应归位",
    "事实：docs 一行式复述 manifest，没有信息增量",
    "事实：模块前端代码缺失是契约/工具链缺失且尚未开发，不是架构禁止",
    "推断：禁止 frontend/index.md，ui.yaml 承载易变声明，rules 承载稳定约束，docs 只留不可推导内容"
  ],
  "impact": [
    "project/modules/*/frontend",
    "project/modules/*/docs",
    "AGENTS.d/rules/workspace/project/modules/**/frontend",
    "project/core/internal/build"
  ],
  "open": [
    "描述符与 Vue 边界",
    "docs 保留标准"
  ]
}
```

### R4 · 2026-12-23 22:30 · human

**原始表达（逐字）**

> 继续思考，补充：
> - 如果bmc的下面子目录、孙目录有需要，是也是也可以创建vue等前端独立内容？还是说会在bmc下实现？

**归纳**

- 背景：模块树可递归，需明确子/孙模块的前端归属。
- 目的：确定子模块能否拥有独立 Vue 内容，以及父子片段如何合并。
- 要求：给出可执行的归属与合并规则。
- 约束：不能破坏统一壳、统一风格与模块继承规则。

**AI 分析**

```json
{
  "basis": [
    "human R4：追问 BMC 子/孙目录是否可创建 Vue 等独立前端内容，还是在 BMC 下实现",
    "project/modules/server/children/bmc/module.json：type service，children 为空，vendors 在 compatibility",
    "AGENTS.d/rules/workspace/project/modules/inheritance.md：父容器/子片段、配置与权限只能加严",
    "project/core/internal/build/types.go：entries 允许 frontend，builder 按模块扫描"
  ],
  "judgement": [
    "事实：子/孙模块可以有自己的 frontend 目录，但只能是片段，不能是独立 SPA",
    "事实：BMC 当前没有子模块，厂商差异暂由 compatibility 与配方承载",
    "推断：只有出现独立 backend/capability/命令时才建子模块；否则在父模块做数据变体"
  ],
  "impact": [
    "AGENTS.d/rules/workspace/project/modules/inheritance.md",
    "AGENTS.d/rules/workspace/project/core/build.md",
    "project/core/internal/build",
    "project/modules/server/children/bmc"
  ],
  "open": [
    "是否现在建厂商子模块"
  ]
}
```

### R5 · 2026-12-23 22:32 · human

**原始表达（逐字）**

> 没什么问题了，需求卡有哪些，梳理一下。

**归纳**

- 背景：设计已收敛，准备进入需求卡与执行阶段。
- 目的：梳理 B48 的卡拆分、依赖与顺序。
- 要求：给出可执行的卡清单和推进顺序。
- 约束：rules 优先；B48 已完成，新批次需避免编号冲突。

**AI 分析**

```json
{
  "basis": [
    "human R5：确认设计无问题，要求梳理需求卡",
    "git log：6c7465f fix(timeline) 068，024c798 067，cf5ddc7 066",
    "AGENTS.d/requirements/archive/068_timelinefix.md：batch B48，status done",
    "AGENTS.d/requirements/index.md：当前无 active 卡"
  ],
  "judgement": [
    "事实：B48 已被 068 时间线修复占用并收口，新前端批次不能复用 B48",
    "事实：新卡从 069 起，建议 B49，四张卡 069-072",
    "推断：按契约、壳、交接、迁移四张推进，rules 在 069 优先"
  ],
  "impact": [
    "AGENTS.d/requirements/069_frontendcontract.md",
    "AGENTS.d/requirements/070_frontendshell.md",
    "AGENTS.d/requirements/071_handover.md",
    "AGENTS.d/requirements/072_frontendmigrate.md"
  ],
  "open": []
}
```

## 标准需求卡

```json
{
  "background": [
    "R1-R5：human 确认 Web 前端整体框架、WYSIWYG 全局、阶段首页、维度抽象、组件库可用、1000 节点、rules 优先。",
    "现状：core/frontend 是四页签演示壳；模块 frontend/index.md 是 Markdown；builder 不解析前端；start.json 的 frontend 仅为模块 ID 数组。",
    "现状：B48 已被 068_timelinefix 占用并 done；本批次为 B49，卡号 069-072。",
    "R3：frontend/index.md 混写 UI 声明、稳定约束与人读说明；docs/index.md 多为 manifest 复述；模块前端代码尚未开始开发。",
    "R4：子/孙模块可以拥有受控前端片段，但不能有独立壳、路由、全局样式或独立 store。"
  ],
  "purpose": [
    "先把内容归位、片段契约、父子合并、构建校验与只读接口做成可执行规则，避免 UI 先写后返工。",
    "为 070 壳与 072 模块迁移提供唯一契约。"
  ],
  "goals": [
    "更新 layout/naming/docs/inheritance/build/api/frontend 规则。",
    "定义 frontend/ui.yaml schema、slot 注册表、片段 ID、extends 与父子合并/回退。",
    "builder 收集、校验、解析片段；start.json 输出解析后的片段清单。",
    "新增 GET /api/v1/modules 与 GET /api/v1/workflows 只读接口。",
    "用 fixture 覆盖父子合并、子禁用回退、非法输入。"
  ],
  "non_goals": [
    "不实现壳、页面、对象地图或执行叠加（070）。",
    "不迁移 BMC/K8s/MySQL（072）。",
    "不实现交接采集/导出（071）。",
    "不新增 dimension 实体、表或目录。",
    "不做模块独立 SPA、路由或全局样式。"
  ],
  "hard_constraints": [
    "module.json 仍是模块唯一声明；frontend/ui.yaml 只承载 UI 声明。",
    "frontend/ 只允许 ui.yaml 与受控 Vue 片段；禁止新增 frontend/index.md，存量 6 个由 072 清零，ui.yaml 存在时不得保留 index.md。",
    "docs/ 只写不可从 manifest/rules 推导的人读内容，禁止复述。",
    "维度只作为视图概念；禁止 dimension 技术实体、目录或表。",
    "父子合并构建期解析；子不得删除父必填字段，不得放宽 confirm/destructive/安全约束。",
    "slot 名全局注册；片段 ID 全局唯一；组件路径必须在模块内。",
    "未启用模块的片段不得进入 start.json 或前端包。",
    "模块禁止直接 import 组件库，只能经 src/ui 包装。",
    "object.actions 的 capability 必须已注册；子模块新增同 capability 的 action 不得把 confirm/destructive 从 true 降为 false。"
  ],
  "acceptance": [
    "python project/core/internal/build/check/consistency.py 退出 0，requirements/index.md 含 069-072 且无 stale。",
    "cd project && go test ./... 通过。",
    "builder 对未知 slot、非法 extends、越界组件路径、重复片段 ID 返回非 0 并列出原因。",
    "start.json 含解析后的片段清单；禁用模块片段不存在。",
    "GET /api/v1/modules 与 /api/v1/workflows 只返回已启用内容，返回 items 而非裸数组。",
    "fixture 覆盖父/子合并、子禁用回退、非法输入。",
    "规则更新经 review 无阻断；禁止新增 frontend/index.md，存量 6 个由 072 清零。"
  ],
  "execution_items": [
    {
      "title": "规则与内容归位",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "layout/naming/docs/inheritance/build/api/frontend 规则同次更新；禁止 frontend/index.md；consistency 通过"
    },
    {
      "title": "ui.yaml 契约与 slot 注册表",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "schema、slot 清单、片段 ID、extends、合并与回退规则可执行且无歧义"
    },
    {
      "title": "builder 收集、校验与解析",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "扫描启用模块 ui.yaml；拒绝未知 slot/非法 extends/越界组件/重复片段；start.json 输出解析结果"
    },
    {
      "title": "只读模块与工作流接口",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "GET /modules 与 /workflows 只返回启用内容，items 列表形状，测试覆盖"
    },
    {
      "title": "fixture 与测试",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "父/子合并、子禁用回退、非法输入均有测试；go test 通过"
    },
    {
      "title": "门禁与规则评审",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "consistency、go test、gate 全通过；规则无阻断"
    }
  ],
  "rounds": [
    {
      "id": "R1",
      "at": "2026-12-23 21:38",
      "actor": "human",
      "summary": "提出 Web 前端整体框架、所见即所得、维度/广度/深度/层级、静态对象与动态流程。"
    },
    {
      "id": "R2",
      "at": "2026-12-23 22:02",
      "actor": "human",
      "summary": "追问目录/模块化/组件库/维度/规则影响，补充交互、命名、关系降噪、阶段首页与 rules 优先。"
    },
    {
      "id": "R3",
      "at": "2026-12-23 22:20",
      "actor": "human",
      "summary": "指出 frontend/index.md 与 docs 内容错位，确认描述符 + Vue 逃逸口，拍板五项。"
    },
    {
      "id": "R4",
      "at": "2026-12-23 22:30",
      "actor": "human",
      "summary": "追问 BMC 子/孙模块是否可拥有独立 Vue 前端。"
    },
    {
      "id": "R5",
      "at": "2026-12-23 22:32",
      "actor": "human",
      "summary": "确认设计无问题，要求梳理需求卡。"
    }
  ],
  "rejected_options": [
    {
      "option": "把 frontend/index.md 整体搬进 rules",
      "why_rejected": "rules 会承载易变字段与展示细节，导致规则频繁变更；应拆成 ui.yaml、rules、docs 三类"
    },
    {
      "option": "新增 dimension 表或目录",
      "why_rejected": "违反 project/naming.md，且引入第二套组织模型；维度应是视图概念"
    },
    {
      "option": "让每个模块自带壳与路由",
      "why_rejected": "破坏统一风格、统一状态与单一页面容器约束"
    },
    {
      "option": "先写壳再补契约",
      "why_rejected": "模块片段无法被构建收集，必然返工；rules 与构建契约必须先落"
    }
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/project/layout.md",
    "AGENTS.d/rules/workspace/project/naming.md",
    "AGENTS.d/rules/workspace/project/docs/docs.md",
    "AGENTS.d/rules/workspace/project/modules/inheritance.md",
    "AGENTS.d/rules/workspace/project/core/build.md",
    "AGENTS.d/rules/workspace/project/core/api/rest.md",
    "AGENTS.d/rules/workspace/project/core/frontend/design.md",
    "AGENTS.d/rules/workspace/project/core/frontend/src/src.md",
    "AGENTS.d/rules/workspace/project/core/frontend/src/components/components.md",
    "AGENTS.d/rules/workspace/project/core/frontend/src/lib/lib.md",
    "AGENTS.d/rules/workspace/project/core/internal/registry/registry.md",
    "AGENTS.d/rules/workspace/project/core/frontend/glossary.md",
    "AGENTS.d/rules/workspace/project/modules/docs.md"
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
    "先改规则与内容归位，再做 ui.yaml 契约。",
    "builder 先支持单模块片段，再支持父子合并与回退。",
    "只读接口只暴露已启用模块与工作流，供 070 导航使用。",
    "最后用 fixture 和 gate 锁定行为。"
  ],
  "open_questions": []
}
```