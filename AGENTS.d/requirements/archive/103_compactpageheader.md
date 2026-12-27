<!--
status: done
owner: dev
batch: B58
labels: frontend,layout,header,design-system
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-27
depends: 101
thread: 101
scope: project/core/frontend,AGENTS.d/rules/workspace/project/core/frontend
source: human 2026-12-27：前端工作区独立入口、说明文案瘦身、统一紧凑页头与明暗主题跟随系统讨论确认
design: —
-->

# 统一紧凑页头

## 时间线

### R1 · 2026-12-27 20:31 · human

**原始表达（逐字）**

> 新需求讨论：
> #前端
> - 项目工作去缺少独立入口
> - 注释信息太多了
> - 页面header区域（页面上方）保持一致的设计，保持少点空间

**归纳**

- 背景：当前前端存在项目工作区缺少独立入口、注释信息过多、页面 header 设计不一致且占用空间的问题。
- 目的：改善入口可发现性、减少说明噪音、统一并压缩页面上方空间。
- 要求：为项目工作区提供独立入口；精简注释信息；页面 header 区域保持一致设计并少占空间。
- 约束：—

**AI 分析**

```json
{
  "basis": [
    "R1：要求项目工作区独立入口、精简注释信息、页面 header 一致并少占空间。",
    "project/core/frontend/src/components/TopBar.vue:21-34：一级导航只有“指挥台”“平台能力”，项目选择器只在进入工作区后显示。",
    "project/core/frontend/src/lib/store.ts:438-448：未选择项目时 setView 拒绝进入工作区视图；CommandCenter.vue:211、226 是目前进入工作区的按钮位置。",
    "前端 23 个组件共 53 处 .ui-hint，另有 command-sub、column-hint、secondary-hint 等说明文案；PlatformView、CommandCenter 与工作区各页 header 结构和高度不一致。",
    "AGENTS.d/rules/workspace/project/core/frontend/design.md 当前规定顶栏一级入口固定为指挥台、平台能力，新增入口需先改规则。"
  ],
  "judgement": [
    "事实：工作区入口目前依附于指挥台按钮或带 project 的 URL，没有独立的一级入口。",
    "事实：页面中的说明文案大量复述规则与系统机制，页头混用眉题、标题、介绍段和不同层级标题。",
    "推断：入口调整、页头统一、文案瘦身有各自可独立验收的范围，宜拆分并串行处理共享文件。"
  ],
  "impact": [
    "TopBar、store 的视图切换与项目上下文、CommandCenter/PlatformView/工作区各页的页头与说明文案",
    "tokens.css、styles.css 与前端设计、组件、任务规则"
  ],
  "open": [
    "“注释”是否仅指 UI 说明文案",
    "未选择项目时点击项目工作区的行为",
    "页头统一后的目标高度与平台页签处理"
  ]
}
```

### R2 · 2026-12-27 20:47 · human

**原始表达（逐字）**

> 补充：
> - 前端要跟随系统，比如系统是暗色前端页面就暗色跟随

**归纳**

- 背景：前端主题目前不跟随操作系统。
- 目的：系统为暗色时页面也显示暗色。
- 要求：前端跟随系统明暗主题。
- 约束：—

**AI 分析**

```json
{
  "basis": [
    "R2：要求前端跟随系统，系统暗色时页面也暗色。",
    "project/core/frontend/src/tokens.css:1-2 固定 color-scheme: light；全仓未引用 prefers-color-scheme、matchMedia 或暗色主题。",
    "静态审计：字面色值只存在于 tokens.css，styles.css 与 Vue 源码无字面色；但 --ink 同时用于文字色与主按钮/选中态底色。"
  ],
  "judgement": [
    "事实：现有令牌集中度可直接扩展两套明暗语义色，无需逐页复制样式。",
    "推断：暗色不能只做整体反色，需要为主操作与选中态区分语义色并验证状态色对比度。"
  ],
  "impact": [
    "tokens.css 的 Light/Dark 令牌与 color-scheme",
    "styles.css 与组件内消费 --ink 的控件、SVG 画布、滚动条与表单控件",
    "前端设计、ui 与任务规则中的系统主题说明"
  ],
  "open": []
}
```

### R3 · 2026-12-27 20:48 · human

**原始表达（逐字）**

> 好，

**归纳**

- 背景：lead 提出四项需求拆分、默认口径与 B58 串行顺序并请求确认。
- 目的：确认该组需求并启动执行。
- 要求：按已确认的四项拆分与默认口径执行。
- 约束：按 101 → 103 → 102 → 104 串行。

**AI 分析**

```json
{
  "basis": [
    "R3：“好，”确认 lead 列出的问题 1-4：注释仅指 UI 说明文案；未选项目时按 URL project → 上次使用项目 → 项目列表第一个；页头单行约 40px、去眉题和介绍段、平台能力三页签收成紧凑切换条；按 B58 建 101-104 四张卡并串行。",
    "当前需求索引：无活动卡，最大归档编号为 100；Git 分支 dev，HEAD 9dd53a8，工作区干净。"
  ],
  "judgement": [
    "事实：human 已确认，可建卡并进入执行，不再停留于讨论。",
    "推断：四张卡属同一需求线程，103 依赖 101、102 依赖 103、104 依赖 102，避免共享文件并发写入。"
  ],
  "impact": [
    "新增 AGENTS.d/requirements/101-104 四张卡并重生成 requirements/index.md",
    "后续按序修改前端源码与绑定规则"
  ],
  "open": []
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：要求页面 header 区域保持一致设计并少占空间；R3 确认统一单行约 40px 页头、去掉眉题与介绍段、平台能力三个子页签收成紧凑切换条。",
    "现状：CommandCenter 总览/接维详情使用眉题 + h1 + 介绍段/返回链接 + 状态 + 按钮；PlatformView 使用大标题 + 段落 + 三个大卡片页签，子页再叠加一层页头；工作区五页使用眉题 + h2 + 提示；平台功能目录正文约在 y=340px 才开始（099-platform-1440.png）。",
    "前序 099 已建立 tokens.css 单一令牌与 48px 顶栏、10px 页面上下内边距、12px 面板间距；尚无共享 PageHeader 组件和页头高度令牌。"
  ],
  "purpose": [
    "用一套共享页头组件和令牌统一所有顶层页面的页头结构、标题层级和高度，把上方固定空间压到最小，让正文更早开始，同时保留状态、主操作与返回能力。"
  ],
  "goals": [
    "新增共享 PageHeader 组件与 token：单行页头包含页面标题（统一 h1、紧凑字号）、可选返回操作、右侧状态/计数与主操作；禁止眉题、装饰性副标题和介绍段。",
    "在 tokens.css 定义 --page-header-height: 40px 及页头相关间距，PageHeader 与页面样式只消费令牌，不写字面尺寸或颜色。",
    "覆盖全部顶层页面：指挥台项目组合、指挥台接维详情、平台能力（功能定义/编排定义/注册表共用一个页头，三子页签为紧凑切换条且不再叠第二层页头）、对象、巡检、访问、作业、执行记录；保留对象清单/地图切换、返回按钮、状态、计数和主操作。",
    "统一标题只显示页面名（如“指挥台”“平台能力”“对象”“巡检”“访问”“作业”“执行记录”）；项目名、状态、操作就地放在页头右侧或保留在上下文面板，不重复堆叠。",
    "页头与内容共享 1600px 最大宽度和水平内边距；1440×900 与 1024×900 下页头保持单行约 40px，正文起始位置不晚于 y≈110px。"
  ],
  "non_goals": [
    "不修改业务数据、接口、动作投影或执行逻辑；不删除列表/地图切换、状态、筛选、搜索、刷新等既有操作。",
    "不改变顶栏 48px、侧栏宽度、固定视口与面板内部滚动机制；不改对象检查器与面板内部的小节标题（仅页面级 header 统一）。",
    "不实现文案瘦身（102）与暗色主题（104）；子页内部工具条和筛选标签仍可在内容区保留。"
  ],
  "hard_constraints": [
    "每个顶层页面只能有一个页面级 PageHeader；平台能力的三个子页不得再各自渲染 PageHeader 或 list-head 页面头。",
    "页头不得隐藏当前页面主操作、返回、状态和计数；标题保持可访问名称；页签保持 role=tablist/tab 语义与键盘切换。",
    "桌面 1440×900 与 1024×900 页头不得换行成双行或产生横向溢出；页面外壳固定视口、正文在面板内部滚动。",
    "所有样式只消费 tokens.css 令牌，不新增字面色、零散 px 间距或新依赖。"
  ],
  "acceptance": [
    "结构验收：新增共享 PageHeader；TopBar 之外的 10 个顶层页面/状态（指挥台总览、指挥台接维详情、平台能力功能定义/编排定义/注册表、对象、巡检、访问、作业、执行记录）全部使用它；不存在眉题、介绍段或重复页面级页头。",
    "尺寸验收：tokens.css 存在 --page-header-height: 40px；浏览器实测 1440×900 与 1024×900 下所有上述页面页头为单行、计算高度 40px（±1px），正文首元素起始 y ≤ 111px；各页高度一致。",
    "操作验收：平台能力三个紧凑页签可点击与键盘切换且内容正确；工作区对象清单/地图切换、返回、搜索入口、状态、计数、主操作仍可达可用；页签/标题 ARIA 语义通过。",
    "稳定性验收：1440×900 与 1024×900 全部页面无横向溢出、html 高度等于视口、无固定区遮挡、控制台错误为空；npm run build、go test ./...、go vet ./...、consistency.py、gate.py 通过；独立评审 PASS 无 blocker；保留每个顶层页面 1440/1024 截图与页头实测值。"
  ],
  "execution_items": [
    {
      "title": "更新统一页头与紧凑布局规则",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "更新设计、组件、UI 与任务规则，明确共享 PageHeader、40px 单行页头、去眉题/介绍段、平台页签紧凑横条、10 个页面接入与 1440/1024 约束；consistency.py 通过。"
    },
    {
      "title": "实现 PageHeader 组件、页头令牌并接入全部顶层页面",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "tokens.css 增加页头令牌；新增 PageHeader 并接入指挥台两状态、平台能力三子页共用页头、工作区五个视图；移除重复 list-head/眉题/介绍段，保留全部操作、状态、计数与 ARIA。"
    },
    {
      "title": "浏览器验证页头高度、正文起点与交互回归",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "在 1440×900 与 1024×900 实测 10 个页面/状态的页头高度、正文 y 起点、换行与溢出；验证平台页签切换、工作区模式/详情、主操作可达、控制台零错误；保存截图与结果。"
    },
    {
      "title": "页头统一独立评审与全量门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立评审核验共享组件单一实现、10 个页面覆盖、无重复页头/眉题、尺寸与响应式、ARIA 与操作保留，给出无 blocker 结论；gate 通过。"
    }
  ],
  "rounds": [
    {
      "id": "R1",
      "at": "2026-12-27 20:31",
      "actor": "human",
      "summary": "当前前端存在项目工作区缺少独立入口、注释信息过多、页面 header 设计不一致且占用空间的问题。"
    },
    {
      "id": "R2",
      "at": "2026-12-27 20:47",
      "actor": "human",
      "summary": "前端主题目前不跟随操作系统。"
    },
    {
      "id": "R3",
      "at": "2026-12-27 20:48",
      "actor": "human",
      "summary": "lead 提出四项需求拆分、默认口径与 B58 串行顺序并请求确认。"
    }
  ],
  "rejected_options": [
    {
      "option": "只在各页删除眉题和缩小字号，不做共享组件",
      "why_rejected": "页头结构会继续分叉，后续主题与文案改动仍需逐页同步。"
    },
    {
      "option": "把平台能力三个大卡片页签保留在页头下方",
      "why_rejected": "会继续占用两到三行高度，与正文尽早开始和单行页头目标冲突。"
    }
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/project/core/frontend/design.md",
    "AGENTS.d/rules/workspace/project/core/frontend/src/components/components.md",
    "AGENTS.d/rules/workspace/project/core/frontend/src/src.md",
    "AGENTS.d/rules/workspace/project/core/frontend/task.md"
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
    "先定义 PageHeader 契约与 40px 页头令牌，统一标题层级和右侧插槽。",
    "平台能力由 PlatformView 输出唯一页头，子视图只保留内容工具条；指挥台两状态与工作区五页逐一接入。",
    "用浏览器测量对比 10 个页面在 1440/1024 的页头高度和正文起点，并回归页签、模式切换与返回。"
  ],
  "open_questions": []
}
```
