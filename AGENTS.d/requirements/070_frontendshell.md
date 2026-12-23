<!--
status: doing
owner: lead
batch: B49
labels: frontend,shell,console,ui
priority: p0
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-23
depends: 069
scope: project/core/frontend,AGENTS.d/rules/workspace/project/core/frontend
source: human 2026-12-23：Web 前端整体框架设计，壳与对象地图
design: —
-->

# 控制台壳与对象地图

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
    "R1-R5：human 确认 Web 前端整体框架、WYSIWYG 全局、阶段首页、维度抽象、组件库可用、1000 节点、关系降噪、简洁交互。",
    "069 先提供 ui.yaml、slot、父子片段、builder 与 /modules /workflows 契约。",
    "现状：core/frontend 仍是四页签演示壳；没有 slot registry、阶段首页、视角或对象地图。",
    "组件库现行规则禁止，已拍板改为经 src/ui 包装的单一组件库。"
  ],
  "purpose": [
    "把 069 的契约落成一个可用的控制台壳，证明 WYSIWYG、阶段首页、多维视角与静态/动态统一画布。",
    "为后续对象模块提供统一容器与交互基线。"
  ],
  "goals": [
    "引入单一组件库并经 src/ui 包装，建立全局 token 与暗/亮、紧凑/舒适。",
    "实现壳：顶栏、左导航、主工作区、右检查器、底部执行 dock。",
    "实现 S0 首次启动、S1 采集/导入、S2 基线确认、S3 日常阶段首页。",
    "实现组织/位置/项目/系统/流程五个视角与维度矩阵、深度/广度控制。",
    "实现对象地图、检查器、关系摘要、as-of 与五态。",
    "实现执行叠加：DAG、四层树、时间线、发现重放。"
  ],
  "non_goals": [
    "不修改 069 的 ui.yaml/slot/builder 契约。",
    "不迁移模块前端（072）。",
    "不实现交接采集/导出（071）。",
    "不做编排图形化编辑与 AI 侧栏。",
    "不做模块独立 SPA、路由或全局样式。"
  ],
  "hard_constraints": [
    "模块只能 import @/ui，禁止直接 import 组件库。",
    "URL 必须承载 scope、视角、选中、过滤、时间，深链可复现。",
    "对象地图默认不画全量关系；500 节点默认可见 ≤200。",
    "1000 节点为上限，大多数项目 <500；超限聚合或切 Canvas。",
    "阶段切换必须可见且可手动覆盖，不静默跳阶段。",
    "离线构建，无 CDN、外部字体、外部图标库。",
    "执行状态以服务端为准，SSE 断线降级轮询。",
    "不新建第二套导航或重复数据源。"
  ],
  "acceptance": [
    "S0/S1/S2/S3 四种阶段首页可切换，深链、前进/后退可复现。",
    "切换视角不丢选中；面包屑、深度控制、广度聚合可用。",
    "500 节点项目默认可见节点 ≤200；1000 节点可加载并操作。",
    "对象地图默认以关系摘要呈现，不出现全量蜘蛛网。",
    "同一执行在 DAG、四层树、时间线三处状态一致；失败可定位到 action 与 artifact。",
    "src/ui 之外 grep 不到组件库直接 import。",
    "vue-tsc、npm run build、gate 通过；离线可打开。",
    "键盘可达性抽查通过；无阻塞性交互问题。"
  ],
  "execution_items": [
    {
      "title": "组件库 spike 与 ui 包装层",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "Naive UI/Arco 二选一；src/ui 包装；token 统一；构建体积与离线可用有记录"
    },
    {
      "title": "壳、导航、状态与 URL",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "顶栏/左导航/主区/检查器/dock 就位；导航由 /modules 生成；URL 深链与前进后退可用"
    },
    {
      "title": "阶段首页 S0-S3",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "四种阶段首页与空状态可切换；阶段建议与手动覆盖可见"
    },
    {
      "title": "视角、维度矩阵与深度/广度",
      "owner": "dev",
      "status": "doing",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "五个内置视角；切视角不丢选中；矩阵下钻；深度/广度控制可用"
    },
    {
      "title": "对象地图与检查器",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "聚焦+一跳上下文；关系摘要；as-of；五态；500 节点可见 ≤200"
    },
    {
      "title": "执行叠加与发现重放",
      "owner": "dev",
      "status": "doing",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "DAG/四层树/时间线同步；dock 常驻；失败定位；发现按 order 重放"
    },
    {
      "title": "验证与门禁",
      "owner": "review",
      "status": "doing",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "vue-tsc/build、离线、键盘、500/1000 节点性能与 gate 全通过"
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
      "option": "继续用四个页签扩展",
      "why_rejected": "无法承载阶段首页、多视角与同一选中跨镜头联动"
    },
    {
      "option": "默认渲染全量关系图",
      "why_rejected": "500/1000 节点会形成蜘蛛网，信息不可读"
    },
    {
      "option": "每个模块自带组件库与主题",
      "why_rejected": "破坏全局风格与离线包体积控制"
    }
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/project/core/frontend/design.md",
    "AGENTS.d/rules/workspace/project/core/frontend/src/src.md",
    "AGENTS.d/rules/workspace/project/core/frontend/src/components/components.md",
    "AGENTS.d/rules/workspace/project/core/frontend/src/lib/lib.md",
    "AGENTS.d/rules/workspace/project/core/frontend/src/ui/ui.md"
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
    "先做组件库 spike 与 token，再做壳与状态。",
    "阶段首页先覆盖 S0/S1/S2/S3，S4 事件态复用执行叠加。",
    "对象地图先做聚焦+一跳与摘要，再做 as-of 与完整重放。",
    "执行叠加与对象地图共享 selection/store，不另起状态。"
  ],
  "open_questions": []
}
```