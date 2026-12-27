<!--
status: done
owner: dev
batch: B58
labels: frontend,navigation,workspace
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-27
depends: —
scope: project/core/frontend,AGENTS.d/rules/workspace/project/core/frontend
source: human 2026-12-27：前端工作区独立入口、说明文案瘦身、统一紧凑页头与明暗主题跟随系统讨论确认
design: —
-->

# 项目工作区独立入口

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
    "R1：用户指出项目工作区缺少独立入口；R3 确认顶栏一级入口改为指挥台、项目工作区、平台能力，未选项目时按 URL project → 上次使用项目 → 项目列表第一个回退。",
    "TopBar.vue:21-34：顶栏一级导航只有指挥台和平台能力，项目选择器仅在工作区内显示；CommandCenter.vue:211、226 是目前进入工作区的操作位置。",
    "store.ts:438-448：workspace 视图在没有 selectedProjectId 时被拒绝并退回指挥台；现网/前端规则规定顶栏一级入口固定为指挥台、平台能力。"
  ],
  "purpose": [
    "让项目工作区成为与指挥台、平台能力并列的一级入口，不依赖先从指挥台按钮进入或手写带 project 的 URL，同时保持各项目上下文隔离与真实数据重取。"
  ],
  "goals": [
    "顶栏一级导航固定为“指挥台 / 项目工作区 / 平台能力”三个入口，1440 与 1024 下均可见、可键盘操作，并以 aria-current 标记当前入口。",
    "点击项目工作区时按优先级解析目标项目：URL 的 project（存在且有效）→ 上次使用的项目（有效）→ 项目列表第一个；解析成功后进入该项目的对象清单视图并写入 URL project。",
    "项目选择器继续只在项目工作区内显示；切换项目后重新加载该项目的对象、landing、动作投影、执行与落地数据，并更新 URL project；在指挥台点击“进入项目工作区”或卡片按钮进入同一上下文。",
    "没有任何项目时项目工作区入口保持可见但不可进入，提示先在指挥台新建或接维项目；指挥台与平台能力仍可正常访问。",
    "指挥台继续只使用独立的 commandProjectId 管理接维项目，不默认取 projects[0]。"
  ],
  "non_goals": [
    "不修改后端 API、项目数据模型、动作投影或执行逻辑。",
    "不在平台能力页显示项目选择器，不在指挥台总览默认选择或自动打开某个项目。",
    "不新增工作区视图或路由，不改变对象/巡检/访问/作业/执行记录的职责边界。"
  ],
  "hard_constraints": [
    "state.selectedProjectId 是项目工作区唯一项目上下文并写入 URL project；切换项目必须以真实 project_id 重取数据，不复用上一项目数据。",
    "URL project 优先级最高；上一次使用项目只能是持久化的非敏感项目标识，必须在项目列表存在才生效，不存储凭据或生产数据。",
    "没有项目时不得进入空工作区或伪造项目上下文；无项目仍保留指挥台和平台能力入口。",
    "不得修改 082–084 凭据安全、网段解析与 086–098 只读域对象语义；不改后端。"
  ],
  "acceptance": [
    "规则验收：design.md、src.md、components.md 更新顶栏一级入口为指挥台/项目工作区/平台能力与未选项目解析顺序；consistency.py 通过。",
    "入口验收：1440×900 与 1024×900 下顶栏同时显示三个一级入口且无横向溢出；在工作区外点击项目工作区能进入真实项目，工作区内当前入口高亮并可用键盘聚焦。",
    "回退验收：带 ?project=<有效id> 刷新后点击项目工作区进入该 id；无 URL project 且浏览器曾使用项目 Y 时进入 Y；首次无 URL 无历史时进入项目列表第一个；maxAge 排除无效/已删项目；无项目时入口禁用并有可读提示。",
    "切换验收：项目选择器切换后 URL project、对象/执行/动作/落地数据均切换为目标项目；指挥台 command_project 与工作区 project 互不污染；直接打开工作区 URL 仍有效。",
    "工程验收：npm run build、go test -count=1 ./...、go vet ./...、consistency.py、gate.py 通过；浏览器控制台无错误；独立评审 PASS 无 blocker；保留入口、回退、切换与无项目状态证据。"
  ],
  "execution_items": [
    {
      "title": "更新顶栏一级入口与工作区项目回退规则",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "更新 design.md、src.md、components.md，明确指挥台/项目工作区/平台能力三个一级入口、项目解析优先级、无项目禁用与上下文隔离；consistency.py 通过。"
    },
    {
      "title": "实现项目工作区独立入口与项目选择回退",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "TopBar 增加项目工作区入口并按 URL → 上次使用 → 第一个项目解析；store 持久化上次工作区项目并在入口、切换、URL 恢复时加载真实数据；无项目时入口禁用有提示；指挥台 commandProjectId 语义不变。"
    },
    {
      "title": "浏览器回归入口、回退、项目切换与 URL",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "在 1440×900 与 1024×900 用浏览器验证 URL 优先、上次项目、首个项目三种回退、项目切换重取数据、直接 URL、无项目状态、键盘操作、无横向溢出与控制台零错误；保存证据。"
    },
    {
      "title": "独立评审与全量门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立评审核验导航规则、项目上下文隔离、数据重取、无项目边界与测试证据，给出无 blocker 结论；gate 通过。"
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
      "option": "只把“项目工作区”做成指挥台卡片上的一个按钮",
      "why_rejected": "仍然依赖指挥台入口，不能称为独立一级入口。"
    },
    {
      "option": "无项目时默认造一个空项目或自动创建项目",
      "why_rejected": "会产生虚假或未确认的项目上下文，违背真实数据与无项目提示要求。"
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
    "先更新导航与项目上下文规则，再改 TopBar 与 store。",
    "入口解析保持单一函数：URL project 优先，其次经校验的上次使用项目，最后项目列表第一个；进入/切换/从指挥台进入时写入上次使用项目。",
    "浏览器逐项覆盖回退、切换、无项目与直接 URL，再进入独立评审。"
  ],
  "open_questions": []
}
```
