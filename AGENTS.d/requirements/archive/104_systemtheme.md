<!--
status: done
owner: dev
batch: B58
labels: frontend,theme,dark-mode,tokens
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-27
depends: 102
thread: 101
scope: project/core/frontend,AGENTS.d/rules/workspace/project/core/frontend
source: human 2026-12-27：前端工作区独立入口、说明文案瘦身、统一紧凑页头与明暗主题跟随系统讨论确认
design: —
-->

# 明暗主题跟随系统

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
    "R2：用户补充要求前端跟随系统，系统为暗色时前端页面也为暗色；R3 确认自动跟随、无需手动切换按钮。",
    "tokens.css:1-2 固定 color-scheme: light，全仓没有 prefers-color-scheme、matchMedia 或暗色主题；静态审计显示字面色值仅在 tokens.css，其余样式与组件消费 var(--*)。",
    "现状中 --ink 同时用于正文文字色和主按钮/选中态背景，--on-ink 为其反色，简单整体替换会导致暗色下控件与文字对比冲突。"
  ],
  "purpose": [
    "让前端自动跟随操作系统明暗主题：暗色系统下使用完整、可读、对比度合格的暗色令牌，亮色系统保持现有明确定义的外观，系统切换时页面实时跟随且无需刷新。"
  ],
  "goals": [
    "在 tokens.css 提供 Light 与 Dark 两套语义令牌；Dark 在 @media (prefers-color-scheme: dark) 下覆盖，根节点使用 color-scheme: light dark 让表单控件、滚动条等原生部件跟随。",
    "为文字色、表面、背景、边框、主操作按钮、选中/激活态、焦点、阴影和青/黄/红状态色补充明确的语义令牌，解决 --ink 双重用途，暗色下保持足够对比度。",
    "所有页面、共享 PageHeader、执行 Dock、对象地图/编排画布 SVG、检查器与空/错/等待/失败状态在明暗两套主题下都可读且一致；不添加手动主题切换按钮、不引入主题库或外部字体。",
    "浏览器按系统偏好实时切换主题，无需刷新；无系统暗色偏好时保持现有亮色外观与布局，不改变 1440/1024 尺寸和无溢出。"
  ],
  "non_goals": [
    "不实现手动明暗切换开关、主题选择器或用户主题偏好持久化。",
    "不修改后端、数据模型、接口或业务逻辑；不改页面结构和文案范围（分别由 101/103/102 负责）。",
    "不引入第三方主题/UI 库，不新增外部资源。"
  ],
  "hard_constraints": [
    "颜色只在 tokens.css 定义；styles.css、Vue scoped 样式、SVG 与内联样式不得出现字面色或 rgba/hsl 字面值。",
    "暗色不是亮色简单反转；正文与背景、状态药丸、主按钮/选中态、焦点轮廓、边框须保持可辨对比（正文及小字号文本 ≥ WCAG AA 4.5:1，大字号/UI 边框/图标 ≥ 3:1）。",
    "主题自动跟随系统且无需刷新；不得通过 JS 覆盖系统偏好或引入闪烁/不可见的首屏背景。",
    "不改动 099 已确立的字体、间距、圆角、壳层尺寸与内容宽度令牌含义。"
  ],
  "acceptance": [
    "令牌验收：tokens.css 含 Light/Dark 两套语义颜色与 color-scheme: light dark；静态扫描 styles.css 与 Vue/TS 无字面色（#/rgb/hsl）残留；字体/间距/圆角/壳层令牌未被破坏。",
    "主题跟随验收：浏览器模拟 prefers-color-scheme: dark 后无需刷新，body/surface/canvas/文字/边框/按钮/状态色计算值切换为暗色值；切回 light 恢复亮色值；原生 select/input/textarea 与滚动条遵循 color-scheme。",
    "对比度验收：脚本实测暗色与亮色主色对（正文、muted、主按钮、选中导航、青/黄/红状态药丸、错误提示、禁用态、焦点轮廓）达到约定对比度；暗色下无白底黑字/黑底黑字残留，SVG 连线与节点可见。",
    "页面验收：1440×900 与 1024×900 下指挥台总览/接维详情、平台能力三页、工作区五页、对象检查器/执行状态在明暗两套主题均无布局溢出与控制台错误；保存明暗对照截图与计算样式证据。",
    "工程验收：npm run build、go test -count=1 ./...、go vet ./...、consistency.py、gate.py 通过；独立评审 PASS 无 blocker。"
  ],
  "execution_items": [
    {
      "title": "更新系统主题跟随与暗色令牌规则",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "更新前端设计、ui、任务与术语规则，明确自动跟随系统明暗、Light/Dark 令牌只在 tokens.css、控件语义色与对比度要求；consistency.py 通过。"
    },
    {
      "title": "实现自动明暗主题令牌与控件语义色",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "tokens.css 增加 dark 覆盖与 color-scheme: light dark、主操作/选中态语义色和暗色状态色；styles.css/组件替换双重 --ink 用途并确保零字面色残留；不加手动切换。"
    },
    {
      "title": "浏览器验证明暗跟随、对比度与全页面回归",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "用 CDP 模拟 light/dark 并在线切换，验证计算颜色随系统改变且无需刷新、关键配对对比度达标、1440/1024 全部页面与 SVG/原生控件正常、无溢出、控制台零错误；保存截图与样式数据。"
    },
    {
      "title": "主题能力独立评审与全量门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立评审核验颜色单一来源、暗色语义完整性、对比度、系统跟随、全页面覆盖与无手动开关，给出无 blocker 结论；gate 通过。"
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
      "option": "仅把亮色令牌整体反色或只改 body 背景",
      "why_rejected": "主按钮、状态色、边框、SVG 会对比不足或残留亮色块，且不可读。"
    },
    {
      "option": "增加应用内明暗切换按钮并持久化偏好",
      "why_rejected": "本次明确要求跟随系统，手动开关增加第二状态来源，超出确认范围。"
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
    "先定义 Light/Dark 语义色与主操作/选中态语义令牌，保持颜色只在 tokens.css。",
    "替换共享样式与组件中 --ink 双重用途，补齐 SVG、状态、阴影与原生控件适配。",
    "用浏览器模拟系统明暗并动态切换，自动检查计算色和对比度，保留全页面明暗截图。"
  ],
  "open_questions": []
}
```
