<!--
status: done
owner: dev
batch: B57
labels: frontend,design-system,layout,tokens,appshell
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-26
depends: —
scope: project/core/frontend,AGENTS.d/rules/workspace/project/core/frontend
source: human 2026-12-26：前端全局字体统一、整体布局统一与凭据/网段/执行同屏接入工作台讨论确认
design: —
-->

# 前端全局字体、设计令牌与统一应用壳层

## 时间线

### R1 · 2026-12-26 08:34 · human

**原始表达（逐字）**

> 新需求讨论
> 前端：
> - 全局字体统一管理
> - 整体页面布局尽量统一，高度、宽度、header、尾部、侧边等等
> - 固定内容尽量减少占用空间，
> - 页面别太高太长，超屏幕范围
> - 凭据、网段、执行，三个是独立功能，但是前端填写时候可以合并在一起显示，尽量不要选择切换才看到。一眼就找到

**归纳**

- 背景：当前前端字体与页面壳层尺寸分散，页面高度和固定区域占用不统一，085 将凭据、网段、接入运行拆为三个分页。
- 目的：统一全局字体与整体布局规范，压缩固定区域和页面高度，同时让三个独立接入能力在前端填写时同屏可见。
- 要求：全局字体统一管理；高度、宽度、header、尾部、侧边等整体布局尽量统一；固定内容减少占用；页面不超过屏幕范围；凭据、网段、执行三个独立功能在填写时合并显示，不通过页签切换，一眼找到。
- 约束：三个功能仍保持独立能力边界，本需求讨论前端呈现与全局规范。

**AI 分析**

```json
{
  "basis": [
    "R1：全局字体、统一布局、压缩固定内容、控制页面高度，以及凭据/网段/执行同屏填写。",
    "styles.css：字体仅在根声明一套，但组件内存在大量零散 rem/px；app-shell 使用 min-height:100vh，顶栏 58px、侧栏 200px、检查器 340px。",
    "CommandCenter.vue 与 AccessConfigPanel.vue：085 把凭据、网段、接入运行分成三个页签且同一时刻只渲染一个配置段。",
    "085 实测：空配置页 900px、3 凭据/7 范围凭据页 1439px；仍采用分页切换查看三类配置。"
  ],
  "judgement": [
    "事实：085 只解决单页高度，没有建立全局字体、壳层和所有页面统一的布局约束。",
    "事实：凭据、网段、接入运行被页签拆开，与新要求“同屏一眼找到”直接冲突。",
    "推断：应拆成“全局设计令牌与统一壳层”和“指挥台同屏接入工作台”两个连续需求。"
  ],
  "impact": [
    "全局字体、字号、颜色之外的排版令牌与统一应用壳层",
    "顶栏、侧栏、页面头部、内容区、尾部/运行 Dock 与响应式规则",
    "CommandCenter 接入工作台布局与凭据/网段/运行组件组织"
  ],
  "open": [
    "字体方案、统一宽度、固定视口滚动、尾部定义、凭据紧凑编辑方式"
  ]
}
```

### R2 · 2026-12-26 09:07 · human

**原始表达（逐字）**

> 确认，查看当前req id，再创建

**归纳**

- 背景：lead 提出全局系统字体栈、统一最大宽度、固定视口与内部滚动、仅保留紧凑 Dock/操作栏、凭据紧凑列表加选中行编辑及多行草稿，并建议拆为两张卡。
- 目的：确认设计口径并按仓库当前最大需求号创建正式需求卡。
- 要求：确认前述方案；先检查当前需求编号，再从下一个可用编号创建。
- 约束：不覆盖或复用已存在的 086–098 需求卡；新卡按现有编号顺序与同代码依赖规则登记。

**AI 分析**

```json
{
  "basis": [
    "R2：human 明确确认，并要求查看当前 req id 后再创建。",
    "git status：分支 dev，HEAD 9149ce6；工作区已有未提交的 086–098 活动需求卡，属于 B56；当前活动卡最大编号为 098。",
    "需求编号规则：三位补零、只递增、不复用；连续卡 thread 指向起始卡并从 R1 复制时间线。",
    "现有 B56 为未完成的活动分组；新前端需求另起 B57，避免与 B56 的 086–098 混合交付。"
  ],
  "judgement": [
    "事实：接下来可用编号是 099 与 100，不是 086/087。",
    "事实：新卡应记录到独立 B57，100 依赖同组 099；不得改动现有 086–098 卡片内容。"
  ],
  "impact": [
    "新增 099_frontendfoundation.md 与 100_commandworkbench.md",
    "重生成 requirements/index.md；现有 086–098 与规则保持不变"
  ],
  "open": []
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：要求全局字体统一管理，整体高度、宽度、header、尾部、侧边等布局统一，固定内容减少占用，页面不超过屏幕范围。",
    "R2：human 确认系统字体栈、统一最大宽度、固定视口内部滚动、紧凑 Dock/操作栏、凭据紧凑列表编辑等建议口径。",
    "代码事实：styles.css 仅根部设置字体族，组件内仍有大量局部分散字号与像素；app-shell 使用 min-height:100vh、顶栏 58px、侧栏 200px、检查器 340px；CommandCenter 另设 max-width:1240px，平台与工作区使用不同内容壳层。"
  ],
  "purpose": [
    "用一套集中维护的字体与布局令牌统一所有页面的视觉和空间规则，让主区域稳定落在视口内，减少固定壳层占用并保持各页面一致。"
  ],
  "goals": [
    "建立集中式全局字体与设计令牌：系统无衬线字体栈、统一等宽字体栈，以及固定字号、字重、行高、间距、圆角、控件高度和边框令牌；组件只消费令牌，不各自声明字体族或零散字号。",
    "建立统一 AppShell：顶栏固定 48px，侧栏宽度统一在 184–200px 范围并可响应式折叠，内容区统一最大宽度 1600px、统一 padding 与 12px 栅格间距；指挥台、平台能力、项目工作区共享同一套壳层尺寸与页面头部规范。",
    "壳层高度固定为 100dvh；仅主内容面板内部滚动，页面本身不因列表、候选或执行树增长而超过屏幕。固定头部、侧栏与顶部操作区域尽量紧凑，不增加装饰性 Footer。",
    "尾部只保留必要的运行 Dock 或页面底部操作栏，高度约 40–44px；没有运行或无需操作时不占位。",
    "统一平台能力、指挥台详情、对象、作业、巡检、访问、执行记录等视图的页面宽度、padding、页头高度、面板间距与响应式断点；1024px 下侧栏或检查器适配，页面无横向溢出。"
  ],
  "non_goals": [
    "不修改后端 API、数据模型、执行逻辑或业务能力归属。",
    "不引入外部字体 CDN、第三方 UI 框架或新的运行时依赖。",
    "不为统一布局而删除页面功能或把所有内容塞进单页。",
    "不实现本次指挥台三栏同屏工作台细节，该部分由连续卡 100 承担。"
  ],
  "hard_constraints": [
    "字体族、字号阶梯、行高、间距、壳层尺寸必须有单一 token 来源；除等宽代码/网段输入外禁止组件自定义字体族。",
    "固定壳层不得占用过多高度；顶部、侧栏和底部固定区域总占用明显小于主工作区。",
    "页面主体不得以 min-height 或内容撑高产生整页纵向滚动；表格、候选列表、执行树等长内容在面板内部滚动。",
    "统一规范必须覆盖所有现有主视图，不能只改指挥台；不得引入页面级横向滚动。"
  ],
  "acceptance": [
    "令牌验收：全局仅一处维护字体族、字号、行高、间距、圆角与壳层变量；静态检查除代码/等宽输入外无组件级 font-family 声明，页面主要控件高度、标题与正文样式一致。",
    "壳层验收：所有主视图顶栏高度一致为 48px，侧栏/内容容器宽度与 padding 符合统一令牌；桌面 1440×900 下主要视图页面自身无纵向滚动（scrollHeight ≤ viewportHeight），长内容在内部面板滚动；无运行任务时 Dock 不占位，有运行时 Dock/操作栏不超过约 44px。",
    "响应式验收：1440×900 与 1024×900 下，指挥台、平台能力、对象、作业、巡检、访问、执行记录页面均无页面级横向溢出、无固定区遮挡内容、关键操作可达。",
    "自动化与评审：npm run build、go test -count=1 ./...、go vet ./...、consistency.py、gate.py 通过；独立评审 PASS 无 blocker，并保留 1440/1024 浏览器截图与宽高实测。"
  ],
  "execution_items": [
    {
      "title": "定义全局字体、设计令牌与统一壳层规则",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "更新前端设计、术语与组件规则，明确系统字体栈、字号/间距/壳层令牌、48px 顶栏、统一内容宽度、100dvh 固定视口与内部滚动、紧凑 Dock/操作栏和 1024 响应式；consistency.py 通过。"
    },
    {
      "title": "实现全局设计令牌与统一 AppShell",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "建立集中字体与布局令牌；TopBar、SideNav、页面容器、PageHeader、检查器、运行 Dock/操作栏统一使用令牌和固定视口壳层；组件硬编码字体与分散尺寸收敛。"
    },
    {
      "title": "迁移全部主视图并完成响应式统一",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "指挥台、平台能力、对象、作业、巡检、访问、执行记录全部迁移到统一壳层与间距；长列表在面板内滚动；1440/1024 无页面级横向溢出与固定区遮挡。"
    },
    {
      "title": "全局布局浏览器审计与截图回归",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "浏览器逐页实测 1440×900 与 1024×900：记录页面宽高、滚动容器、顶栏/侧栏/尾部尺寸，确认页面自身不超过视口、关键操作可见且无控制台错误；保存截图。"
    },
    {
      "title": "全局前端规范独立评审与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立评审核验令牌单一来源、壳层一致性、全部主视图迁移、响应式、构建与门禁，给出无 blocker 结论。"
    }
  ],
  "rounds": [
    {
      "id": "R1",
      "at": "2026-12-26 08:34",
      "actor": "human",
      "summary": "背景：当前前端字体与页面壳层尺寸分散，页面高度和固定区域占用不统一，085 将凭据、网段、接入运行拆为三个分页。"
    },
    {
      "id": "R2",
      "at": "2026-12-26 09:07",
      "actor": "human",
      "summary": "背景：lead 提出全局系统字体栈、统一最大宽度、固定视口与内部滚动、仅保留紧凑 Dock/操作栏、凭据紧凑列表加选中行编辑及多行草稿，并建议拆为两张卡。"
    }
  ],
  "rejected_options": [
    {
      "option": "只调整指挥台单页的间距和卡片",
      "why_rejected": "无法统一全局字体与壳层，也不能保证其他页面不再超屏或风格漂移。"
    },
    {
      "option": "引入外部字体或重量级 UI 框架快速统一",
      "why_rejected": "项目要求离线可用、轻量且不新增依赖，应使用系统字体栈和现有 Vue 组件令牌。"
    }
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/project/core/frontend/design.md",
    "AGENTS.d/rules/workspace/project/core/frontend/glossary.md",
    "AGENTS.d/rules/workspace/project/core/frontend/task.md",
    "AGENTS.d/rules/workspace/project/core/frontend/src/components/components.md"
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
    "先建立单一令牌文件/根变量与壳层尺寸，不直接在各页面零散改像素。",
    "用统一 AppShell/PageHeader 结构承载全屏视图与工作区视图，保留平台/项目职责边界。",
    "逐页迁移并实测视口锁定、内部滚动与响应式，最后独立评审。"
  ],
  "open_questions": []
}
```
