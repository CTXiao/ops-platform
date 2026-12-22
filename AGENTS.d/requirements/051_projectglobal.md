<!--
status: accepted
owner: lead
batch: B29
labels: rules,project,global,contracts
priority: p1
hats: lead,dev,review
actions: design,implement,verify
targets: workspace,project
updated: 2026-12-22
depends: —
scope: AGENTS.d/rules/workspace/project/core,project/core/api,project/core/internal/store,project/core/internal/build,project/core/main.go,project/platform.json,project/Makefile,project/conf
source: human 2026-12-22：除了父子的，project全局的是否也有需要思考的
design: —
-->

# project 全局标准

## 时间线

### R1 · 2026-12-22 20:40 · human

**原始表达（逐字）**

> 除了父子的，project全局的是否也有需要思考的？

**归纳**

- 背景：父子标准只解决纵向一致；project 横向标准（版本、接口、数据、配置、安全、可观测、交付、质量、AI）尚未统一。
- 目的：找出所有模块都必须遵守的全局项，按“卡住别人”的程度排序。
- 要求：给出缺口清单、现状判断与优先级，先做地基项。
- 约束：一次只做一组，不把全部全局项塞进一张卡。

**AI 分析**

```json
{
  "basis": [
    "human：除了父子的，project 全局是否也需要思考",
    "project/core/api/router.go 第 129-136 行：writeError 只返回 error，没有稳定 code",
    "project/core/main.go 第 39 行：build 用 -platform 手写版本；platform.json 未注入二进制",
    "project/core/api/auth.go 第 134-157 行：只在拒绝时写审计，成功请求不写",
    "project/core/internal/store/schema 只有 001_init.sql；builder 收集 migrations 但无执行器",
    "project/core/main.go 第 60-70 行：配置全部来自 flag，config.example.yaml 未被读取",
    "project/core/internal/build/check/consistency.py：可扫描规则，但 PR 门禁仍靠人工",
    "AGENTS.d/rules/workspace/project/core/log.md：日志已统一，可作可观测基线"
  ],
  "judgement": [
    "事实：9 类全局项中，身份/接口/数据/配置/安全/可观测/交付/质量/AI 均有缺口",
    "事实：错误码、迁移器、配置、版本注入、成功审计、fixtures/CI 六项最卡后续模块",
    "推断：错误码与版本注入改动小、影响全局，应先做",
    "推断：迁移器缺失会让模块加表无处执行，属于结构性风险"
  ],
  "impact": [
    "project/core/api 错误体与错误码包",
    "project/core/main.go 版本注入与配置加载",
    "project/core/internal/store 迁移执行器",
    "project/core/internal/build 兼容校验与 fixtures",
    "project/Makefile 与 PR 门禁脚本"
  ],
  "open": [
    "首批错误码清单",
    "版本注入方式",
    "迁移文件命名与执行顺序",
    "配置白名单与 vault 是否第一期"
  ]
}
```

## 标准需求卡

```json
{
  "background": [
    "身份：platform.json 是版本源，但未注入二进制；depends_on.platform 只判空。",
    "接口：REST 风格已定，错误体缺 code，集合无分页。",
    "数据：单 SQLite，但只有一个 001 文件，模块 db/migrations 无执行器。",
    "配置：只有命令行参数，config.example.yaml 未被读取；凭据引用无解析器。",
    "安全：反代鉴权与写组已实现，成功请求不写审计。",
    "可观测：日志与 trace 已统一，healthz 只有计数，无指标。",
    "交付：dist 单目录与静态交叉编译已具备，版本未注入，无升级/回滚步骤。",
    "质量：有单测，无集成/E2E、无 CI、无模块 fixtures 回放。",
    "AI：规则齐全，数据集格式已定，导出端点未实现。"
  ],
  "purpose": [
    "让所有模块共享同一套版本、接口、数据、安全、交付与质量标准。",
    "先补地基项，避免后续模块各自造轮子。"
  ],
  "goals": [
    "统一错误码与 {error, code} 错误体。",
    "版本从 platform.json 注入二进制，并在构建期校验 depends_on.platform。",
    "成功写请求与能力执行写审计。",
    "提供模块迁移执行器，按依赖顺序执行并记录版本。",
    "配置四级合并（命令行 > 环境变量 > 文件 > 默认），解析 env/vault/secret/ref。",
    "builder 校验 fixtures 存在，PR 门禁一次跑 go test、npm build、consistency。"
  ],
  "non_goals": [
    "不建设指标与告警系统。",
    "不做 TLS 终结与多租户。",
    "不在本卡内实现全部模块的 fixtures 内容。"
  ],
  "hard_constraints": [
    "错误码必须稳定，不复用可变文案。",
    "凭据只允许 env/vault/secret/ref 四种引用。",
    "迁移必须按模块依赖顺序执行，失败即停。",
    "CI 门禁失败不得合并。"
  ],
  "acceptance": [
    "错误响应统一为 {error, code}，接口测试断言 code。",
    "/healthz 返回注入后的平台版本；依赖范围不满足时 build 返回非 0。",
    "成功写请求在 audit_log 留记录，测试断言 actor/action/object/execution。",
    "迁移执行器按顺序执行 001 与模块 migrations，失败即停并有测试。",
    "配置四级优先级与四种凭据引用均有测试。",
    "PR 门禁脚本一次运行 go test、npm run build、consistency 并返回非 0 阻断。"
  ],
  "execution_items": [
    {
      "title": "错误码与 API 错误体",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "acceptance": "错误统一 {error, code}，常用场景有稳定 code，测试覆盖",
      "target": "project"
    },
    {
      "title": "版本注入与平台兼容校验",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "acceptance": "版本来自 platform.json，不满足依赖范围时 build 失败",
      "target": "project"
    },
    {
      "title": "成功请求审计",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "acceptance": "成功写请求落 audit_log，测试断言四要素",
      "target": "project"
    },
    {
      "title": "模块迁移执行器",
      "owner": "dev",
      "status": "open",
      "hat": "dev",
      "action": "implement",
      "acceptance": "按依赖顺序执行并记录版本，失败即停，测试覆盖",
      "target": "project"
    },
    {
      "title": "配置优先级与凭据解析",
      "owner": "dev",
      "status": "open",
      "hat": "dev",
      "action": "implement",
      "acceptance": "四级优先级与四种引用解析，测试覆盖",
      "target": "project"
    },
    {
      "title": "后端分层与模块注册漂移校验",
      "owner": "dev",
      "status": "open",
      "hat": "dev",
      "action": "implement",
      "acceptance": "api 不再依赖 internal/store；builder 校验有 backend 入口的模块已注册，测试覆盖",
      "target": "project"
    },
    {
      "title": "同步规则并跑一致性",
      "owner": "lead",
      "status": "open",
      "hat": "lead",
      "action": "design",
      "acceptance": "受影响的 core 规则同次更新，consistency 通过",
      "target": "workspace"
    },
    {
      "title": "fixtures 与 PR 门禁",
      "owner": "dev",
      "status": "open",
      "hat": "dev",
      "action": "implement",
      "acceptance": "builder 校验 fixtures 存在，门禁脚本可阻断失败",
      "target": "project"
    }
  ],
  "rounds": [
    {"id": "R1", "at": "2026-12-22 20:40", "actor": "human", "summary": "追问 project 全局是否也需要提前统一。"}
  ],
  "rejected_options": [
    {"option": "把所有全局项塞进一张卡", "why_rejected": "验收边界过大，无法独立评审与回滚"},
    {"option": "继续用自由文本错误，后续再统一", "why_rejected": "前端与 AI 会依赖文案，替换成本更高"}
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/project/core/api/rest.md",
    "AGENTS.d/rules/workspace/project/core/build.md",
    "AGENTS.d/rules/workspace/project/core/log.md",
    "project/core/api/router.go",
    "project/core/internal/store",
    "project/Makefile"
  ],
  "open_questions": [
    "首批错误码清单",
    "版本注入方式",
    "迁移文件命名规则",
    "vault 是否第一期支持"
  ]
}
```