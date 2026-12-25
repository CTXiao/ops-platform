<!--
status: done
owner: dev
batch: B55
labels: frontend,ux,commandcenter,compact-layout
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-26
depends: —
scope: project/core/frontend,AGENTS.d/rules/workspace/project/core/frontend
source: human 2026-12-26：新需求页面高度过长，需要优化
design: —
-->

# 指挥台页面高度优化

## 时间线

### R1 · 2026-12-26 00:29 · human

**原始表达（逐字）**

> 新需求：页面高度过长，需要优化

**归纳**

- 背景：082–084 上线后指挥台接入配置、运行、证据、候选与记录全部纵向堆叠，桌面页面高度达到 2000–2900px，首屏看不到完整工作区。
- 目的：在保留全部功能与真实状态的前提下显著降低页面高度和滚动距离。
- 要求：优化页面高度，使主要接维动作与当前工作面板集中在首屏并可快速切换。
- 约束：本次 human 未指定具体布局方案，由 lead 按渐进披露与不丢功能原则收敛验收。

**AI 分析**

```json
{
  "basis": [
    "human R1：新需求为页面高度过长需要优化。",
    "现场截图 outputs/output_agent/lead/082-access-config.png：1440px 宽页面高度约 2900px；prod-082-access-config.png：空配置页面高度约 2024px。",
    "CommandCenter.vue：接入配置、证据输入、候选确认、覆盖与活动全部纵向堆叠；AccessConfigPanel.vue 同时展示凭据、网段、计划运行三段。"
  ],
  "judgement": [
    "事实：页面过高来自多个大区块同时展开与凭据绑定选项全部平铺，而不是内容本身必要全部同屏。",
    "推断：使用页内分页只显示当前工作区，并折叠已有凭据的绑定明细，可以在不删除能力和真实数据的前提下显著降低高度。"
  ],
  "impact": [
    "CommandCenter.vue：单项目接维页按凭据、网段、接入运行、发现与确认、覆盖与记录分页；下一动作直接切换对应页。",
    "AccessConfigPanel.vue：按传入 section 只展示当前段；已有凭据的绑定范围折叠为摘要并保留展开编辑。",
    "CSS 与浏览器回归：1440/1024 宽度高度指标、分页可达、键盘/ARIA 与保存持久化。"
  ],
  "open": []
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：human 提出页面高度过长需要优化。",
    "现有生产接入页在 1440px 宽度下约 2024px 高；含 3 条凭据、7 个规范化范围的本地回归页约 2900px 高。",
    "当前指挥台同时纵向展示凭据、网段、接入运行、证据、候选、覆盖和活动，且每条凭据绑定范围全部平铺。"
  ],
  "purpose": [
    "让指挥台单项目接维的关键动作和当前工作区集中可见，减少无效纵向滚动，同时保持全部接维能力、真实状态和已有配置可编辑。"
  ],
  "goals": [
    "单项目接维页使用页内分页：凭据、网段、接入运行、发现与确认、覆盖与记录；同一时刻只展示一个工作面板。",
    "下一动作根据真实状态定位到对应分页，不改变原有状态判断或后端数据。",
    "已有凭据的范围绑定默认折叠为选中摘要，可展开逐项编辑；保留多行凭据、批量保存、只读自动发现凭据与删除能力。",
    "压缩指挥台冗余纵向间距，覆盖与活动在宽屏并排；1024px 宽度下无横向溢出且所有分页可用。",
    "分页具有可访问的 tab/tablist/tabpanel 语义与明显选中态，切换不触发额外后端写入。"
  ],
  "non_goals": [
    "不移除证据、候选、覆盖、活动、凭据或网段功能，不把数据搬到其他页面。",
    "不改后端 API、数据库、并发编排或凭据加密逻辑。",
    "不重设计平台能力页、项目工作区数据页或全局顶栏。",
    "不通过隐藏错误、空状态、来源、真实计数或取消/重跑入口来缩短页面。"
  ],
  "hard_constraints": [
    "所有真实状态、计数与提示保持可见或仅在对应分页内可见，不得伪造或省略业务状态。",
    "已有配置的保存、删除、绑定、显式确认、计划启动、运行重试和取消功能不得回归。",
    "只改前端展示与受影响前端规则，不引入新的事实源、本地分类枚举或新的依赖。",
    "页面高度验收使用浏览器实际 document.documentElement.scrollHeight；同时检查 1024px 宽度无横向溢出与控制台无错误。"
  ],
  "acceptance": [
    "分页验收：1440px 宽度进入有配置的项目时仅显示一个分页面板；依次点击凭据、网段、接入运行、发现与确认、覆盖与记录均能显示对应真实内容，ARIA selected 同步；下一动作 CTA 切换并定位正确分页。",
    "高度验收：1440×900 视口下空项目详情页高度 ≤1100 CSS px；同一视口含 3 条凭据与 7 个规范化范围时，凭据页高度 ≤1500 CSS px 且首屏包含下一步、分页条与凭据工作区开头；其他分页均 ≤1700 CSS px。",
    "凭据紧凑验收：已有绑定默认折叠且摘要显示已选范围，点击可展开并修改绑定后保存持久化；自动发现凭据仍只读，不参与批量保存；浏览器无控制台错误。",
    "响应式验收：1024px 宽度下分页条可横向滚动或换行、无页面级横向溢出，主要按钮可操作。",
    "自动化与评审：go test -count=1 ./...、go vet ./...、npm run build、consistency.py、gate.py 通过；独立评审 PASS 且无 blocker。"
  ],
  "execution_items": [
    {
      "title": "定义指挥台分页与紧凑展示规则",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "更新前端组件规则，明确单项目指挥台使用页内分页、下一动作定位、凭据绑定折叠摘要和 1024 响应式；规则同步 confirmed_by human，consistency.py 通过。"
    },
    {
      "title": "重构指挥台详情为五个页内工作区",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "CommandCenter 只渲染当前分页面板，五个分页承载全部原有凭据、网段、运行、证据候选与覆盖活动能力；下一动作 CTA 切到对应分页；分页 ARIA 与选中态正确。"
    },
    {
      "title": "压缩凭据编辑与覆盖记录布局",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "AccessConfigPanel 按 section 只渲染当前段；已有绑定折叠显示摘要并可展开编辑，批量保存/删除/只读自动发现凭据保持；覆盖与活动宽屏并排；构建通过。"
    },
    {
      "title": "浏览器高度与响应式回归",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "1440/1024 浏览器回归落地：空页与 3 凭据/7 范围页面高度达到验收阈值，五页切换、CTA 定位、绑定折叠展开保存、自动发现只读、无控制台错误与无页面级横向溢出均有截图和数值证据。"
    },
    {
      "title": "页面高度优化独立评审与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立评审核验分页可达、功能不丢、ARIA、高度实测、1024 响应式、构建与门禁，给出无 blocker 结论。"
    }
  ],
  "rounds": [
    {
      "id": "R1",
      "at": "2026-12-26 00:29",
      "actor": "human",
      "summary": "human 提出新需求：页面高度过长，需要优化。"
    }
  ],
  "rejected_options": [
    {
      "option": "直接删除证据、候选、覆盖或活动区块，或把配置搬到其他页面",
      "why_rejected": "会减少接维能力并破坏既有信息架构；应通过页内分页和折叠渐进披露降低高度。"
    }
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/project/core/frontend/src/components/components.md",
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
    "单项目指挥台固定头部与紧凑状态区，下接五个页内分页。",
    "凭据、网段、接入运行三个分页复用 AccessConfigPanel 的 section 分段；发现与确认、覆盖与记录在 CommandCenter 内分区。",
    "已有绑定的范围明细默认折叠但摘要可见，展开后可编辑。",
    "使用 1440 与 1024 宽度浏览器实测 scrollHeight、scrollWidth 与交互。"
  ],
  "open_questions": []
}
```
