<!--
status: done
owner: dev
batch: B56
labels: access,credentials,readonly,security,observability
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-26
depends: —
scope: project/core/api/access,project/core/internal/store,AGENTS.d/rules/workspace/project/core/api/access,AGENTS.d/rules/workspace/project/core/internal/store
source: human 2026-12-26 08:27：根据报告，整理需求卡；依据 outputs/output_agent/lead/probe_report.md
design: project/core/api/access/access.md
-->

# 只读凭据适用性与失败分类模型

## 时间线

### R1 · 2026-12-26 08:27 · human

**原始表达（逐字）**

> 根据报告，整理需求卡

**归纳**

- 背景：human 要求依据现网只读摸底报告整理需求卡。
- 目的：把报告中同账号权限差异、口令过期、传输兼容、服务缺陷等访问事实转为凭据适用性模型需求。
- 要求：扩展凭据公开元数据与状态，使只读验证结果、适用目标/协议/权限层级、有效期与失败类别可观测且不泄露秘密。
- 约束：不保存明文、不自动改密、不轮换试密、不跨目标刷凭据；保持既有项目隔离与加密保管边界。

**AI 分析**

```json
{
  "basis": [
    "human R1：根据报告，整理需求卡。",
    "probe_report.md:43-52、54-80、134：同为普通用户 HDM 可读而 iBMC3 权限不足；旧 RGOS 传输兼容差异；NET-086 口令过期提示改密；后续旧锐捷重试出现认证被拒。",
    "报告145、134：密码过期/服务自身错误需可观测，不自动改密、不跨目标试探。现有 access 规则只覆盖项目作用域、加密保管、显式绑定、来源与有效期，没有适用性/只读验证结果/失败分类。"
  ],
  "judgement": [
    "事实：凭据“配置存在”不等于“对某目标只读可用”；权限层级、协议/TLS/SSH 兼容、有效期和失败原因决定后续能力能否执行。",
    "推断：把验证结果与失败分类作为凭据/目标绑定的公开元数据，可指导后续计划与人工处理；敏感秘密保持原边界。"
  ],
  "impact": [
    "project/core/api/access 与 project/core/internal/store 及规则。",
    "模块能力可报告自身只读验证结果/错误类别，但本卡不改各模块清单；前端展示如需另立卡。"
  ],
  "open": [
    "哪些失败可自动重试由策略限定：认证拒绝、口令过期、权限不足、服务端缺陷原则上不自动重试；网络超时允许人工/后续计划按限额重试。",
    "现网账号是否已被临时锁定需运维核实，本卡只记录可观测状态。"
  ]
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：根据报告，整理需求卡。",
    "报告：同一普通权限账号在 HDM 可读、在 iBMC3 权限不足，管理员账号可读后者。",
    "报告：旧 RGOS 需要传输算法兼容；NET-086 登录提示口令过期 971 天并要求改密，拒绝后会话关闭；后续复测旧锐捷同账号返回认证被拒，已停止重试。",
    "现有 access 契约已有项目隔离、AEAD 保管、显式绑定、模块来源、运行时发现与有效期，但缺少按目标/协议/权限层级的适用性与只读验证失败分类。"
  ],
  "purpose": [
    "让平台安全地知道“哪条凭据对哪类目标能以什么权限只读访问、上次结果与原因是什么”，避免把失败当成功或反复试密造成锁定。"
  ],
  "goals": [
    "在现有目标侧凭据模型上扩展公开元数据：认证/传输协议、权限层级、来源模块引用、有效期/过期状态、只读验证状态、最近验证时点与失败类别。",
    "定义绑定适用性：凭据可在哪个项目/范围/模块或协议族使用，区分未验证、只读可用、可用但能力受限（降级）、不可用；适用性必须来自受控只读验证或模块执行结果。",
    "定义失败分类枚举：认证失败、权限不足、口令过期/必须改密、传输或算法不兼容、目标超时/不可达、服务端缺陷、协议/数据解析不支持、未知；每类带是否可自动重试与人工处理提示类别。",
    "口令过期、认证被拒、权限不足只能记录/告警式投影，不自动改密、不自动换更高权限账号、不自动扩大目标集合；达到拒绝状态后不得继续循环尝试。",
    "对外 API/执行输入输出只暴露公开元数据与 has_secret；密文仅存储适配器可见，明文仅在执行/认证边界。",
    "运行时发现凭据与手工凭据共用同一验证/状态模型；有效期过期不得标为可用。"
  ],
  "non_goals": [
    "不修改密码、不重置口令、不切换账号权限、不做凭据轮换/猜解/撞库/跨目标全局试密。",
    "不新增明文字段、不改变 AEAD 主密钥与业务库分离边界，不把密文/密钥暴露给前端。",
    "不实现自动修复网络/SSH 算法/服务缺陷，不自动重启或改配置。",
    "不在本卡实现前端可视化页面或具体协议采集适配器。"
  ],
  "hard_constraints": [
    "所有访问与验证必须带服务端校验的 project_id 与模块来源；目标侧凭据不得复用为平台登录凭据。",
    "明文与主密钥不得进入 Git、日志、证据、执行输入输出、错误消息、前端回显或 AI 上下文。",
    "验证结果只能是公开枚举/摘要/时间，不携带原始密码、Token、认证头、口令过期提示全文中的敏感信息。",
    "禁止自动改密/切换高权限账号/跨目标尝试；认证失败和口令过期不能自动重试到锁定。",
    "成功/失败状态不得由客户端伪造，必须带可信模块执行上下文与观测时点；未知/未验证不能默认可用。",
    "对现有数据库与 API 的迁移必须向后兼容且不破坏已保存密文的解密；规则同步须遵守 confirmed_by 要求。"
  ],
  "acceptance": [
    "模型与迁移验收：公开契约/存储迁移能保存协议、权限层级、只读验证状态、最近时点、失败类别、有效期/过期状态及来源；已有密文记录迁移后仍可解密且无需改明文存储格式。",
    "状态机验收：单测覆盖未验证→只读可用/可用但受限/不可用→重新验证，口令过期、认证拒绝、权限不足、传输不兼容、超时、服务缺陷、字段不支持各自映射；非自动重试类别不被自动重试。",
    "安全验收：API 仅返回公开元数据与 has_secret；错误/日志/审计/前端不出现明文、密文原始字段、主密钥或认证头；项目隔离与执行边界测试全部通过。",
    "端到端模拟验收：合成模块执行器分别返回成功只读、403 权限不足、口令过期、SSH/TLS 不兼容、超时，验证结果准确回写/投影且不会自动改密或尝试其他账号。",
    "规则与门禁验收：access 规则与 store schema 规则同次更新；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 通过；独立评审 PASS 无 blocker。"
  ],
  "execution_items": [
    {
      "title": "设计凭据适用性、只读验证状态与失败分类规则",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "更新 access 规则，定义公开元数据、状态枚举/迁移、可自动重试边界、人工处理提示、项目/来源约束与不自动改密/试密要求；明确 access 与 store 契约同步及兼容迁移策略；consistency.py 通过。"
    },
    {
      "title": "实现适用性元数据、状态投影与安全持久化",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "扩展 access API 与存储迁移，注册只读验证结果/失败分类/适用性公开投影；保持密文与主密钥边界、项目隔离与旧数据兼容；不新增明文存储。"
    },
    {
      "title": "状态机、安全与不自动重试测试",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "新增状态转换、权限差异、口令过期、认证失败、传输不兼容、超时、字段不支持单测及项目隔离/脱敏测试；断言非自动重试类别不会自动改密、换账号或扩大目标；旧密文兼容。"
    },
    {
      "title": "独立评审与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立 review 核对 凭据适用性模型、状态机、安全边界、迁移兼容与规则同步 的契约、只读边界、敏感信息、合成夹具、规则同步与测试证据，给出无 blocker 结论；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 全部通过。"
    }
  ],
  "rounds": [
    {
      "id": "R1",
      "at": "2026-12-26 08:27",
      "actor": "human",
      "summary": "human 要求依据现网只读摸底报告整理需求卡。"
    }
  ],
  "rejected_options": [
    {
      "option": "遇到认证失败/权限不足自动改用管理员账号或继续重试",
      "why_rejected": "报告已显示权限层级差异和认证拒绝风险，自动升级或重试可能锁定账号、扩大访问面并违反显式绑定。"
    },
    {
      "option": "把验证结果或错误详情直接存原始响应/含账号口令的消息",
      "why_rejected": "可能泄露凭据与目标信息；只应保存公开枚举、时间与安全摘要。"
    }
  ],
  "rule_impact": [
    "project/core/api/access/access.md",
    "AGENTS.d/rules/workspace/project/core/internal/store/schema/schema.md",
    "project/core/api/access",
    "project/core/internal/store"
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
    "先冻结错误/状态枚举与自动重试策略，再扩展 API/存储与模块执行结果回传。",
    "通过合成执行器验证全部状态，不接现网改密或试密流程；前端展示与整体计划策略联动另立卡。"
  ],
  "open_questions": [
    "哪些失败可自动重试由策略限定：认证拒绝、口令过期、权限不足、服务端缺陷原则上不自动重试；网络超时允许人工/后续计划按限额重试。",
    "现网账号是否已被临时锁定需运维核实，本卡只记录可观测状态。"
  ]
}
```
