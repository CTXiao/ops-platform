<!--
status: done
owner: lead
batch: B06
labels: governance,requirements
priority: p1
hats: lead,dev
actions: design,implement,verify
targets: workspace
updated: 2026-12-21
depends: —
scope: AGENTS.d/rules/workspace/requirement/card.md,AGENTS.d/rules/workspace/requirement/execution.md,AGENTS.d/rules/workspace/requirement/status.md,AGENTS.d/rules/workspace/agent/roles/dev/access.md,AGENTS.d/rules/workspace/project/tooling/scaffold/scaffold.md,project/tooling/scaffold/scaffold.py,project/tooling/scaffold/template/requirement.md,project/tooling/check/consistency.py,AGENTS.d/requirements/**
source: human 2026-12-21：需求卡需完整记录人类原话、归纳、AI 分析与 JSON 标准卡
design: —
-->

# 需求卡信息完整性

## 时间线

### R1 · 2026-12-21 10:13 · human

**原始表达（逐字）**

> 新需求：
> @D:\ai_workspace\dsh_workspace\ops-platform\AGENTS.d\rules/workspace/requirement/card.md  这个内容似乎是缺失的？比如人类聊天内容的信息似乎没有？背景信息、目的等等？
> # 补充：
> - 需求卡按照时间线发展的顺序，自上而下，记录所有信息
> - 期间可能人类与ai多次交互，才会得到最终的答案
> - 代办的需求卡，是旧的，不管他的格式，也不用修复
> ## 人类提供的信息
> - 原始表达要全部收录
> - 背景、目的、要求等等，要提取归纳总结
> ## ai分析思考的信息
> - 根据人类信息和rules要求，结合项目实际情况的分析思考
> - 按照json格式要求整理标准需求卡内容

**归纳**

- 背景：047 已把需求卡改为时间线 + JSON 标准卡，但“建卡前多轮对话如何补录”“AI 分析如何结合项目实际”“JSON 结构如何校验”仍未成文；execution.md、dev access.md、scaffold 默认值与新格式仍不一致。
- 目的：让需求卡完整保留人类与 AI 多轮往返的过程和最终结论，新会话只读卡即可接手，且结构化内容可被脚本校验。
- 要求：时间线按发生顺序补录全部 human 输入；原始表达逐字全收录；归纳背景、目的、要求、约束；AI 分析结合 rules 与项目实际并按 JSON 记录；标准需求卡按固定键与类型整理；旧待办卡不迁移、不修复。
- 约束：旧卡（batch<B06，含 005/007/008/013）保持原格式；密钥与真实凭据不得入库；旧轮次只追加不改写；不新增 handoff/design/spec 文档。

**AI 分析**

```json
{
  "basis": [
    "human R1：时间线记录全部信息；human 与 AI 可能多轮交互；原始表达全收录；背景/目的/要求等提炼归纳；AI 分析结合 rules 与项目实际；按 JSON 整理标准需求卡；旧待办卡不修复",
    "AGENTS.d/rules/workspace/requirement/card.md 第 15、22-26、52-57、59-67 行：已有时间线、三段式与 JSON 必填键，但未要求建卡时补录收敛前轮次，也未定义 JSON 值与 rounds 的对应",
    "AGENTS.d/rules/workspace/requirement/execution.md 第 10 行仍要求在卡内 ## 执行项 增加行，与 card.md 只允许 ## 时间线 与 ## 标准需求卡 两个二级章节冲突",
    "AGENTS.d/rules/workspace/agent/roles/dev/access.md 第 10 行只允许 dev 改 ## 执行项，B06+ 卡实际执行项在标准需求卡 JSON 内",
    "project/tooling/scaffold/scaffold.py 第 377 行默认 --batch B01；batch.md 规定 B00-B05 闭组、不再收新卡",
    "project/tooling/scaffold/template/requirement.md 第 21、58 行只写日期；card.md 第 52 行要求 YYYY-MM-DD HH:MM",
    "project/tooling/check/consistency.py 第 272-311、313-397 行只校验章节存在与必填键，不校验归纳四类、原始引用、AI 分析 JSON、rounds 与时间线对应、TODO 占位",
    "AGENTS.d/requirements/005/007/008/013 均为 B03/B04 旧待办卡；047 已 done 并归档"
  ],
  "judgement": [
    "047 的主体方向正确，但“记录所有信息”还缺三条硬约束：建卡时补录收敛前全部 human 轮次、AI 分析必须引用项目实际证据、标准卡 rounds 必须与时间线一一对应",
    "execution.md、dev access.md、scaffold 默认批次与模板时间戳是现存冲突；不改会让新卡同时违反两份 active 规则",
    "旧卡按 batch<B06 走 legacy 解析，不迁移；新卡用 TODO 拒绝与 JSON 校验把“建卡即完整”落到脚本",
    "AI 侧只保留分析 JSON，不逐字收录 AI 完整回复；human 原话与 AI 分析分别有唯一落点，避免第二来源"
  ],
  "impact": [
    "AGENTS.d/rules/workspace/requirement/card.md",
    "AGENTS.d/rules/workspace/requirement/execution.md",
    "AGENTS.d/rules/workspace/requirement/status.md",
    "AGENTS.d/rules/workspace/agent/roles/dev/access.md",
    "AGENTS.d/rules/workspace/project/tooling/scaffold/scaffold.md",
    "project/tooling/scaffold/scaffold.py",
    "project/tooling/scaffold/template/requirement.md",
    "project/tooling/check/consistency.py",
    "AGENTS.d/requirements/048_cardinfo.md 与 requirements/index.md"
  ],
  "open": [
    "“全部信息”是否还要逐字收录 AI 的完整回复；本卡按只收 human 原话 + AI 分析 JSON 处理",
    "“待办旧卡”是否只按 batch<B06 判定；本卡按是处理，005/007/008/013 全部走 legacy"
  ]
}
```

## 标准需求卡

```json
{
  "background": [
    "047 已把需求卡改为时间线 + JSON 标准卡，但建卡前多轮对话如何补录、AI 分析如何结合项目实际、JSON 结构如何校验仍未成文。",
    "execution.md 仍要求 ## 执行项，dev access.md 只允许 dev 改该章，与 card.md 只允许两个二级章节冲突。",
    "scaffold.py 默认 batch B01，模板时间戳只到日期，与 batch.md、card.md 不一致。",
    "005/007/008/013 是 B03/B04 旧待办卡，按 human 要求不迁移、不修复。"
  ],
  "purpose": [
    "让需求卡完整保留谁在何时说了什么、AI 如何判断、最终结论是什么，新会话只读卡即可接手。",
    "让 human 原话、归纳、AI 分析与标准卡各自单一来源，且能被脚本校验。",
    "消除新旧规则与脚手架之间的冲突。"
  ],
  "goals": [
    "时间线按发生顺序补录收敛前全部 human 输入，每轮逐字原文 + 四类归纳 + AI 分析 JSON。",
    "标准需求卡用固定键与类型承载背景、目的、目标、非目标、约束、验收、执行项与轮次索引。",
    "consistency.py 校验轮次三段、原始引用、归纳四类、AI JSON、标准卡键与类型、rounds 对应与 TODO 拒绝。",
    "scaffold 生成含时分时间戳的骨架，默认 batch 进入当前受约束组。",
    "execution.md、dev access.md 与新格式对齐。"
  ],
  "non_goals": [
    "不迁移、不修复 005/007/008/013 等 batch<B06 旧卡。",
    "不新建 handoff、design、spec 等第二份需求文档。",
    "不把 AI 的完整聊天回复逐字入库；AI 侧只保留分析 JSON。",
    "不引入第三方 JSON Schema 依赖。"
  ],
  "hard_constraints": [
    "旧轮次只追加、不改写；结论变化写新轮次或更新标准卡 JSON。",
    "原始表达逐字收录 human 文字，含错别字、标点、列表符号与路径；密钥与真实凭据脱敏。",
    "标准需求卡 JSON 是结构化字段唯一来源；卡头字段不在 JSON 重复。",
    "rounds 与 ## 时间线 一一对应；execution_items 每项必须有 title/owner/status/acceptance。",
    "batch<B06 旧卡走 legacy 解析，新校验不对其报错。",
    "含 TODO 占位的 B06+ 卡不得通过 consistency。"
  ],
  "rejected_options": [
    {"option": "只保留 source 摘要，不补录聊天", "why_rejected": "无法还原多轮收敛过程，human 明确要求全部信息"},
    {"option": "把 human 原话塞进 JSON", "why_rejected": "长文本转义、可读性差；时间线引用块更适合逐字留存"},
    {"option": "一次性迁移全部旧卡", "why_rejected": "human 明确旧卡不管、不修复"},
    {"option": "继续默认 batch B01", "why_rejected": "B00-B05 已闭组，新卡会绕过新格式校验"}
  ],
  "rule_impact": [
    "重写 card.md 的时间线、标准需求卡与登记节",
    "改 execution.md、status.md、dev/access.md 的执行项口径",
    "改 scaffold.md、scaffold.py、template/requirement.md",
    "扩展 consistency.py",
    "重生成 requirements/index.md"
  ],
  "read_decision": {
    "targets": ["workspace"],
    "hats": ["lead", "dev"],
    "actions": ["design", "implement", "verify"]
  },
  "acceptance": [
    "B06+ 卡缺少 ## 时间线、## 标准需求卡、三段式、四类归纳、AI JSON 或必填键时，consistency.py 报错并以非 0 退出。",
    "rounds 与时间线 R<N>、时间戳不一致，或卡内含 TODO 占位时，consistency.py 报错。",
    "005/007/008/013 在新版 consistency.py 下零报错，执行项数保持 0/5、0/1、0/1、4/10。",
    "scaffold.py req 生成的 R1 时间戳含 YYYY-MM-DD HH:MM，默认 batch 为 B06，骨架含 TODO 且未补齐时 consistency 报错。",
    "execution.md 与 dev/access.md 对 B06+ 只引用 JSON execution_items，legacy 才用 ## 执行项；全文无强制 ## 执行项 的表述。",
    "consistency.py 与 status.py --group B06 均通过；index.md 重生成且只列 active 卡。",
    "047 归档卡在新校验下仍通过。"
  ],
  "plan": [
    "先重写 card.md，明确补录、原文范围、四类归纳、AI 证据与 JSON 键/类型。",
    "再对齐 execution.md、dev access.md，消除 ## 执行项 冲突。",
    "更新 scaffold 模板、默认批次与提示。",
    "扩展 consistency.py 的轮次与标准卡校验，旧卡走 legacy。",
    "跑校验与旧卡回归，重生成 index；留 human 确认项。"
  ],
  "execution_items": [
    {"title": "重写 requirement/card.md", "owner": "lead", "status": "done", "acceptance": "时间线补录、原文范围、四类归纳、AI 证据、JSON 键与类型、旧卡分流成文"},
    {"title": "对齐 execution.md、status.md 与 dev access.md", "owner": "lead", "status": "done", "acceptance": "B06+ 只引用 JSON execution_items；legacy 保留 markdown；done 判定改为 status；无 ## 执行项 冲突"},
    {"title": "更新 scaffold 模板与默认批次", "owner": "dev", "status": "done", "acceptance": "R1 时间戳含时分；默认 batch B06；骨架含 TODO 提示"},
    {"title": "扩展 consistency.py 轮次与标准卡校验", "owner": "dev", "status": "done", "acceptance": "三段、引用、归纳、AI JSON、rounds 对应、TODO 均校验；旧卡零报错"},
    {"title": "验证并重生成 index", "owner": "dev", "status": "done", "acceptance": "consistency、status、scaffold 测试通过；旧卡执行项数不变"},
    {"title": "human 确认并归档", "owner": "human", "status": "done", "acceptance": "human 确认 diff；卡转 done 并移入 archive"}
  ],
  "open_questions": [
    "“全部信息”是否还要逐字收录 AI 的完整回复；本卡按只收 human 原话 + AI 分析 JSON 处理。",
    "“待办旧卡”是否只按 batch<B06 判定；本卡按是处理，005/007/008/013 全部走 legacy。"
  ],
  "rounds": [
    {"id": "R1", "at": "2026-12-21 10:13", "actor": "human", "summary": "要求需求卡按时间线记录全部信息，人类原文全收录、背景/目的/要求提炼，AI 分析结合 rules 与项目实际并整理 JSON 标准卡；旧待办卡不修复"}
  ]
}
```
