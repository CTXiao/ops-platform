<!--
status: done
owner: dev
batch: B58
labels: frontend,copy,ux
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-27
depends: 103
thread: 101
scope: project/core/frontend,AGENTS.d/rules/workspace/project/core/frontend
source: human 2026-12-27：前端工作区独立入口、说明文案瘦身、统一紧凑页头与明暗主题跟随系统讨论确认
design: —
-->

# 页面说明文案瘦身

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
    "R1：用户指出“注释信息太多了”；R3 确认这里的注释指页面上的 UI 说明文案，不包括源码注释。",
    "现状：前端 23 个组件共 53 处 .ui-hint，另有 command-sub、column-hint、secondary-hint 等说明；AccessConfigPanel 各栏均有多句格式/机制说明，PlatformView/FunctionPanel 反复解释平台页边界，CommandCenter 空状态与次级区域多次复述规则。"
  ],
  "purpose": [
    "减少页面中的解释性噪音，让用户一眼看到状态、数据和下一步操作；同时保留安全、确认、错误、格式约束与空状态引导，不因瘦身丢失必要信息。"
  ],
  "goals": [
    "清除复述系统机制、重复解释规则、显而易见的格式说明和客套式长句；把仍有价值的信息压缩为一句话或就地 placeholder。",
    "保留四类必要信息：错误/告警；确认/破坏性操作与只读提示；简短的安全与格式约束；空状态的一句话下一步（以及必要的状态原因如漂移/过期/失败）。",
    "重点范围：AccessConfigPanel、CommandCenter、PatrolView、AccessView、ProjectActionsView、ObjectWorkspace/ObjectMap/ObjectList、ExecutionView、PlatformView 子视图（FunctionCatalog/FunctionPanel/OrchestrationView/RegistryView）、InspectorPanel、WorkflowRunPanel/WorkflowView、Onboarding 与 OnboardingRunStatus。",
    "形成可审查的删除/压缩/保留清单：每个保留的说明项归属四类之一并保持最短表述；不改变字段标签、值、状态和操作名称。"
  ],
  "non_goals": [
    "不修改源码注释；不改需求卡、规则文档中的说明正文。",
    "不删除错误提示、确认门槛、破坏性提示、只读/安全约束、必要输入格式、空状态下一步与失败原因。",
    "不改变页面布局结构、接口、数据、交互逻辑或状态语义（页头结构由 103 负责）。"
  ],
  "hard_constraints": [
    "任何删除或压缩都不得使异常、等待确认、失败、破坏性或只读状态失去可读提示；必要安全与格式约束仍可在页面上找到。",
    "不得用隐藏信息的 tooltip-only 代替关键安全/确认说明，不引入新依赖或外部文案服务。",
    "保留的说明仍使用 tokens.css 令牌，不新增字面色或本地样式。"
  ],
  "acceptance": [
    "文案清单验收：输出保留/压缩/删除清单，逐项标注保留类别；页面中不再存在复述系统实现机制、重复规则或寒暄式的整句说明；保留项均为一句话以内（必要格式示例可含简短短语）。",
    "功能与语义验收：错误、告警、确认/破坏性、只读、等待确认/失败/漂移/过期、空状态下一步、凭据加密与自动发现只读约束、网段输入格式在对应场景仍可见且含义不变。",
    "浏览器验收：1440×900 与 1024×900 遍历指挥台、平台能力三页、工作区五页及检查器/执行状态，关键状态与操作仍可见可用，控制台错误为空，无新增溢出。",
    "工程验收：npm run build、go test -count=1 ./...、go vet ./...、consistency.py、gate.py 通过；独立评审 PASS 无 blocker；保存瘦身前后的页面截图或文本对照证据。"
  ],
  "execution_items": [
    {
      "title": "更新页面文案精简与必要提示保留规则",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "更新前端设计、组件与任务规则，明确 UI 文案不包含源码注释、删除范围、四类保留信息与关键安全/格式/确认提示不得消失；consistency.py 通过。"
    },
    {
      "title": "盘点并精简页面说明文案",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "逐组件清理重复解释与实现细节说明，压缩必要约束为空状态/placeholder/短句；交付删除/压缩/保留清单；不改变状态、标签、值、操作和交互。"
    },
    {
      "title": "浏览器回归提示、状态与布局",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "在 1440×900 与 1024×900 验证错误/确认/只读/失败/漂移/过期/空状态和凭据/网段提示仍可见且可读，关键操作可达，无新增溢出、控制台零错误；保存前后对照。"
    },
    {
      "title": "文案瘦身独立评审与全量门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立评审核验清单完整性、无必要提示丢失、无规则复述残留、无源码注释误删，给出无 blocker 结论；gate 通过。"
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
      "option": "把所有 .ui-hint 一律删除",
      "why_rejected": "会连安全、只读、确认、格式约束和空状态下一步一起删掉，导致状态不可理解。"
    },
    {
      "option": "把说明统一收进悬浮 tooltip 或帮助文档",
      "why_rejected": "关键确认与安全提示不能在需要时不可见，且引入额外交互与依赖。"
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
    "先定义保留白名单与四类必要信息，再逐组件盘点并删除/压缩。",
    "优先处理指挥台接入工作台、平台能力子视图与工作区空状态；保留安全、确认、错误与格式约束。",
    "用浏览器回归所有关键状态，并以静态文本清单和前后截图佐证。"
  ],
  "open_questions": []
}
```
