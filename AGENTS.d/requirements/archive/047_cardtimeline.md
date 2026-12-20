<!--
status: done
owner: lead
batch: B06
labels: governance,requirements
priority: p1
hats: lead
actions: design,migrate,implement
targets: workspace
updated: 2026-12-20
depends: —
scope: AGENTS.d/rules/workspace/requirement/**,AGENTS.d/rules/workspace/document.md,AGENTS.d/rules/workspace/project/tooling/scaffold/scaffold.md,project/tooling/check/**,project/tooling/scaffold/**,AGENTS.d/requirements/**
source: human 2026-12-20：需求卡按时间线记录全部信息，原始表达全收录，AI 分析按 JSON 整理；建卡即 accepted
design: —
-->

# 需求卡时间线与 JSON 标准内容

## 时间线

### R1 · 2026-12-20 22:20 · human

**原始表达（逐字）**

> @D:\ai_workspace\dsh_workspace\ops-platform\AGENTS.d\rules\workspace\requirement\card.md  这个内容似乎是缺失的？比如人类聊天内容的信息似乎没有？背景信息、目的等等？

**归纳**

- 背景：`requirement/card.md` 要求 `## 背景与原始要求`，但四张 active 卡都没有该章，`consistency.py` 也不校验章节。
- 目的：让需求卡承载人类原始对话与动机，而不是只剩一句压缩来源。
- 要求：—（本轮为提问，未给改动要求）
- 约束：—

**AI 分析**

```json
{
  "basis": [
    "AGENTS.d/rules/workspace/requirement/card.md 第 14、43 行要求卡能判断“为什么”并写 ## 背景与原始要求",
    "AGENTS.d/requirements 下 005_serveracceptance、007_execution、008_rulematch、013_v4compliance 均无该章",
    "project/tooling/check/consistency.py 只校验卡头、编号、depends、执行项与 index，不校验章节",
    "AGENTS.d/requirements/archive 下 041–046 按旧格式写过 ## 背景与原始要求"
  ],
  "judgement": [
    "规则有要求、检查无覆盖，章节退化为建议，active 卡全部省略",
    "### 原始表述 只要求“含义性原话”，逐字对话没有落点；source 是指针，不代替原始要求",
    "## 目标 说做什么，不说为什么；动机只存在于定位的一句话里"
  ],
  "impact": [
    "AGENTS.d/rules/workspace/requirement/card.md",
    "project/tooling/scaffold/template/requirement.md",
    "project/tooling/check/consistency.py（status.py 复用其 parse_card）",
    "AGENTS.d/rules/workspace/document.md 的 L3 证据口径"
  ],
  "open": [
    "原始表达是否必须逐字",
    "目的是否独立成节",
    "是否加入脚本校验"
  ]
}
```

### R2 · 2026-12-20 22:33 · human

**原始表达（逐字）**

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

- 背景：人类与 AI 多轮交互才收敛，卡需要保留过程，而不只是结论。
- 目的：卡按时间线记录全部信息；人类原文全量留存，结论经提炼；AI 分析与方案用 JSON 表达，便于机器校验。
- 要求：时间线自上而下追加；原始表达全收录；背景/目的/要求提炼归纳；AI 分析结合 rules 与项目实际，产出 JSON 标准卡内容。
- 约束：旧卡（存量待办）不按新格式改，也不修复。

**AI 分析**

```json
{
  "basis": [
    "human R2：时间线、原始表达全收录、提炼归纳、JSON 标准内容、旧卡不修",
    "project/tooling/check/consistency.py 的 parse_card 是卡解析唯一入口，status.py 复用",
    "AGENTS.d/rules/workspace/requirement/card.md 现行章节与卡头字段",
    "AGENTS.d/rules/workspace/document.md L3 证据：聊天原始记录不默认读"
  ],
  "judgement": [
    "卡切成两段结构：## 时间线 只追加、逐字 + 归纳 + AI 分析 JSON；## 标准需求卡 是唯一 JSON 事实源",
    "卡头继续持有 status/owner/batch 等索引字段，JSON 不重复，避免第二来源",
    "旧卡按 batch<B06 走 legacy 解析，不迁移、不报错",
    "验收与执行项从 JSON 取，index 与 status 视图不变"
  ],
  "impact": [
    "requirement/card.md 结构与必填键",
    "template/requirement.md 骨架",
    "consistency.py parse_card 与校验，status.py 随之一致",
    "project/tooling/scaffold/scaffold.md 生成内容表",
    "AGENTS.d/requirements/index.md 重生成"
  ],
  "open": [
    "“代办的需求卡”指 005/007/008/013 等全部存量卡，还是仅指带 hold 的卡",
    "时间线时间戳是否要精确到分钟与时区",
    "JSON 是否需要 plan 键，或方案只写轮次小节"
  ]
}
```

### R3 · 2026-12-20 22:50 · human

**原始表达（逐字）**

> 补充：转accepted这个动作似乎有点多余
> - 我觉得简单一点，卡不通过不创建
> - 卡创建了就代表通过了。
> - 卡创建了，就必须是完整的才好。

**归纳**

- 背景：现行流程要求 proposed→accepted 两次确认；卡已存在却未通过，半成品容易堆积。
- 目的：去掉多余确认动作，用「建卡即通过」保证卡要么不存在、要么完整可用。
- 要求：取消 proposed；建卡即 accepted；建卡必须完整。
- 约束：—

**AI 分析**

```json
{
  "basis": [
    "human R3：转 accepted 多余；卡不通过不创建；建卡即通过；建卡必须完整",
    "AGENTS.d/rules/workspace/requirement/status.md 现行 proposed→accepted 两层确认",
    "AGENTS.d/rules/workspace/requirement/card.md 第 14、79 行与 status 字段枚举",
    "project/tooling/check/consistency.py 的 STATUS 集合、proposed 校验与 group_state 的 planning",
    "project/tooling/scaffold/scaffold.py 需求卡默认 status=proposed"
  ],
  "judgement": [
    "删除 proposed：状态集收敛为 accepted/doing/done/dropped，建卡即 accepted",
    "建卡门槛前移：必填键、验收、执行项在创建时校验，不达标不建",
    "doing 改由执行项 status=doing 判定，取代“有未完成项才算 doing”的模糊边界",
    "组状态 planning 依赖 proposed，随之不可达，删除"
  ],
  "impact": [
    "requirement/status.md、card.md、batch.md",
    "AGENTS.d/rules/workspace/document.md 的对象生命周期行",
    "project/tooling/scaffold/scaffold.md 与 scaffold.py 默认状态",
    "project/tooling/check/consistency.py 状态集、校验与 index 口径",
    "存量卡不受影响：无 proposed 卡，legacy 解析保持"
  ],
  "open": [
    "accepted 是否强制至少一条执行项（本卡取“是”，仅对 B06+ 强校验）"
  ]
}
```


### R4 · 2026-12-20 23:00 · human

**原始表达（逐字）**

> 还是保留accepted把，没问题

**归纳**

- 背景：R3 提出取消 `proposed` 与「转 accepted」两步确认；实施中把 `accepted` 保留为建卡即进入的状态。
- 目的：确认状态名继续用 `accepted`，不再引入第二个待确认状态。
- 要求：保留 `accepted`；不恢复 `proposed`。
- 约束：—

**AI 分析**

```json
{
  "basis": [
    "human R4：保留 accepted",
    "R3 结论：不设 proposed，建卡即 accepted",
    "AGENTS.d/rules/workspace/requirement/status.md 新状态机 accepted→doing→done"
  ],
  "judgement": [
    "accepted 作为建卡即进入的状态保留，含义是“已确认待实施”",
    "不恢复 proposed：未确认的需求在对话里收敛，不落盘",
    "doing 仍由执行项 status=doing 驱动，与 accepted 边界清晰"
  ],
  "impact": [
    "无新增规则或代码；仅确认状态命名，不产生迁移"
  ],
  "open": []
}
```

### R5 · 2026-12-20 23:24 · human

**原始表达（逐字）**

> 通过

**归纳**

- 背景：047 余最后一项「独立评审与提交」。
- 目的：评审通过，结束本卡。
- 要求：通过，可提交。
- 约束：—

**AI 分析**

```json
{
  "basis": [
    "human R5：通过",
    "047 执行项 6/7，剩余项为独立评审与提交",
    "consistency.py 与 status.py 的验证结果均通过"
  ],
  "judgement": [
    "评审由 human 直接给出，视为独立评审 pass，不再另起评审会话",
    "7 项全部完成，卡转 done，并按 archive.md 归档"
  ],
  "impact": [
    "047 卡转 done 并移入 AGENTS.d/requirements/archive",
    "requirements/index.md 重生成"
  ],
  "open": []
}
```
## 标准需求卡

```json
{
  "background": [
    "人类与 AI 需多轮交互才收敛需求；现有卡只留压缩结论，过程与原始表述丢失。",
    "card.md 要求 ## 背景与原始要求，但四张 active 卡都没有该章，consistency.py 也不校验章节。",
    "现行流程要求 proposed→accepted 两次确认：卡已存在却未通过，半成品容易堆积。"
  ],
  "purpose": [
    "让需求卡自带完整过程：谁在何时说了什么、AI 如何判断、结论是什么。",
    "让结构化内容可被脚本校验，避免规则写了却不执行。",
    "取消多余确认：卡要么不存在，要么完整可用。"
  ],
  "goals": [
    "需求卡按时间线自上而下追加每轮 human 原话、归纳与 AI 分析。",
    "人类原始表达逐字全收录；背景、目的、要求、约束按固定四类提炼。",
    "卡末尾用单个 JSON 块承载标准需求卡内容，作为结构化字段唯一来源。",
    "取消 proposed：建卡即 accepted，未确认前不建卡。",
    "consistency.py 对 batch>=B06 的卡校验 JSON 必填键、验收与执行项一致性。"
  ],
  "non_goals": [
    "不迁移、不修复 005/007/008/013 等存量卡格式。",
    "不新增 design/spec 等第二份需求文档。",
    "不引入第三方 JSON Schema 依赖。"
  ],
  "hard_constraints": [
    "旧轮次只追加、不改写；修订结论通过新增轮次表达。",
    "原始表达逐字收录 human 文字，含错别字、标点与列表符号。",
    "结构化字段唯一来源是 ## 标准需求卡 的 JSON 块。",
    "卡头持有 status/owner/batch/labels/priority/targets/hats/actions/updated/depends/scope/source/design/hold，JSON 不重复这些事实。",
    "不设 proposed；建卡即 accepted，且必须有验收与至少一条执行项。",
    "doing 判定唯一依据：至少一条执行项 status=doing。",
    "B00–B05 旧卡按 markdown 执行项解析，新校验不对其报错。"
  ],
  "rejected_options": [
    {
      "option": "每轮追加整份标准卡快照",
      "why_rejected": "全文重复，漂移且难校验"
    },
    {
      "option": "把人类原话也塞进 JSON",
      "why_rejected": "长文本转义、可读性差；引用块更适合逐字留存"
    },
    {
      "option": "一次性迁移全部旧卡",
      "why_rejected": "human 明确旧卡不管、不修复"
    },
    {
      "option": "保留 proposed 作草稿态",
      "why_rejected": "human 明确多余；未确认的在对话里收敛，不落盘"
    }
  ],
  "rule_impact": [
    "重写 AGENTS.d/rules/workspace/requirement/card.md",
    "改 requirement/status.md、batch.md 的生命周期与组状态",
    "改 AGENTS.d/rules/workspace/document.md 的需求卡生命周期行",
    "改写 project/tooling/scaffold/template/requirement.md",
    "改写 project/tooling/check/consistency.py 与 scaffold.py",
    "更新 AGENTS.d/rules/workspace/project/tooling/scaffold/scaffold.md 的 req 说明"
  ],
  "read_decision": {
    "targets": [
      "workspace"
    ],
    "hats": [
      "lead",
      "dev"
    ],
    "actions": [
      "design",
      "migrate",
      "implement",
      "verify"
    ]
  },
  "acceptance": [
    "batch>=B06 的卡缺少 ## 标准需求卡 JSON 块，或缺少 background/purpose/goals/non_goals/hard_constraints/acceptance/execution_items/rounds 任一必填键时，consistency.py 报错并以非 0 退出。",
    "卡内二级章节只有 ## 时间线与 ## 标准需求卡 时视为合规；出现其他二级章节或改写旧轮次时被报错。",
    "`status: proposed` 被判为非法状态；status.md、batch.md、card.md、consistency.py、scaffold.py 中无 proposed 残留。",
    "accepted 卡没有执行项、doing 卡没有 status=doing 的执行项、done 卡有未完成项、dropped 卡带执行项时，consistency.py 报错。",
    "旧卡 005/007/008/013 在新版 consistency.py 下零报错，执行项数保持 0/5、0/1、0/1、4/10。",
    "scaffold.py req 生成默认 accepted 的骨架卡；未补齐必填内容时 consistency.py 报缺键，补齐后通过。",
    "python project/tooling/check/status.py --group B06 能读出本卡执行项数与状态，不因 JSON 解析失败。",
    "card.md 必填键、模板骨架键、consistency.py 校验键三者一致，无第三份定义。"
  ],
  "plan": [
    "重写 card.md：时间线三段式、JSON 必填键、建卡即 accepted、旧卡分流。",
    "重写模板：R1 骨架 + 标准 JSON 骨架。",
    "consistency.py：解析 JSON 标准块并校验；legacy 卡走原 markdown 逻辑；删除 proposed 与 planning。",
    "status.md、batch.md、document.md、scaffold.md 同步口径。",
    "scaffold.py：需求卡默认 accepted。"
  ],
  "execution_items": [
    {
      "title": "重写 requirement/card.md",
      "owner": "lead",
      "status": "done",
      "acceptance": "卡只有 ## 时间线 与 ## 标准需求卡 两段；必填键、建卡即 accepted、旧卡分流成文"
    },
    {
      "title": "改 status.md / batch.md / document.md 生命周期",
      "owner": "lead",
      "status": "done",
      "acceptance": "四处无 proposed 残留；组状态只剩 ready/landing/landed"
    },
    {
      "title": "换 scaffold 模板 requirement.md",
      "owner": "lead",
      "status": "done",
      "acceptance": "模板含 R1 三段与 JSON 必填键骨架"
    },
    {
      "title": "consistency.py 支持 JSON 标准卡",
      "owner": "dev",
      "status": "done",
      "acceptance": "B06+ 缺块/缺键/状态矛盾报错；legacy 卡解析不变"
    },
    {
      "title": "scaffold.py 需求卡默认 accepted",
      "owner": "dev",
      "status": "done",
      "acceptance": "生成的卡 status=accepted，无 proposed 选项"
    },
    {
      "title": "验证并重生成 index",
      "owner": "dev",
      "status": "done",
      "acceptance": "consistency.py / status.py --group B06 均通过，旧卡执行项数不变"
    },
    {
      "title": "独立评审与提交",
      "owner": "review",
      "status": "done",
      "acceptance": "评审无 blocker；diff 只含本卡 scope；commit 信息带 Human-Confirmed: yes"
    }
  ],
  "open_questions": [
    "“代办的需求卡”指 005/007/008/013 等全部存量卡；本卡按全部存量卡理解。",
    "时间线时间戳精度：本卡按 YYYY-MM-DD HH:MM（Asia/Shanghai）。",
    "plan 键是否保留为非执行项的方案说明。"
  ],
  "rounds": [
    {
      "id": "R1",
      "at": "2026-12-20 22:20",
      "actor": "human",
      "summary": "指出卡缺少人类聊天内容、背景与目的"
    },
    {
      "id": "R2",
      "at": "2026-12-20 22:33",
      "actor": "human",
      "summary": "定下时间线、逐字收录、提炼归纳、JSON 标准卡、旧卡不修"
    },
    {
      "id": "R3",
      "at": "2026-12-20 22:50",
      "actor": "human",
      "summary": "取消 proposed 与转 accepted：建卡即通过，建卡必须完整"
    },
    {
      "id": "R4",
      "at": "2026-12-20 23:00",
      "actor": "human",
      "summary": "保留 accepted 状态，不恢复 proposed"
    },
    {
      "id": "R5",
      "at": "2026-12-20 23:24",
      "actor": "human",
      "summary": "评审通过，可提交并归档"
    }
  ]
}
```