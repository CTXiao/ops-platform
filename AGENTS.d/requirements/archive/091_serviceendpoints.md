<!--
status: done
owner: dev
batch: B56
labels: service,endpoint,health,web,fingerprint
priority: p2
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-26
depends: 090
scope: project/modules/service/module.json,project/modules/service/children/endpoint,AGENTS.d/rules/workspace/project/modules/service/service.md,AGENTS.d/rules/workspace/project/modules/service/children/endpoint
source: human 2026-12-26 08:27：根据报告，整理需求卡；依据 outputs/output_agent/lead/probe_report.md
design: project/modules/service/children/endpoint/endpoint.md
-->

# 服务入口健康与 Web 管理台只读指纹

## 时间线

### R1 · 2026-12-26 08:27 · human

**原始表达（逐字）**

> 根据报告，整理需求卡

**归纳**

- 背景：human 要求依据现网只读摸底报告整理需求卡。
- 目的：把报告中 FTP 缺陷、Nacos 只读状态与 Web 登录面观察固化为通用服务入口模型。
- 要求：建模服务入口的健康、协议栈与只读指纹，区分可达、需认证、异常和服务自身缺陷。
- 约束：仅无副作用的只读探测；不提交登录、不绕过认证、不读取业务数据或配置值。

**AI 分析**

```json
{
  "basis": [
    "human R1：根据报告，整理需求卡。",
    "probe_report.md:100-105：FTP 有应答但服务端报 tcp_wrappers 编译错误；Nacos 2.4.1 cluster 模式 auth 开启、state 可只读获取；22 个 Web URL 多数为登录/SSO 页面，2 个连接异常。",
    "probe_report.md:132：需要表达 FTP 健康异常、Nacos、Web 认证差异与指纹。"
  ],
  "judgement": [
    "事实：TCP 开放不等于服务健康，HTTP 200 也可能只是登录页；服务缺陷和认证要求应成为一等可观测状态。",
    "推断：先建立通用的只读入口观察对象与安全 GET/横幅探测，不把每个 Web 管理台硬编码进 OS 或 MySQL 模块。"
  ],
  "impact": [
    "service.endpoint 子模块与 service 父清单/规则。",
    "与 090 共享 service 父清单，须排在其后。",
    "为后续按产品建设管理台只读适配器提供事实入口，不实现它们的业务 API。"
  ],
  "open": [
    "本轮仅观察到登录面信号；各 Web 管理台登录后的只读 API 适配需按产品另立卡并用真实只读账号采样。"
  ]
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：根据报告，整理需求卡。",
    "报告实测：FTP 两地址 TCP 可达但服务端返回配置/编译缺陷错误，无法登录。",
    "报告实测：Nacos 2.4.1、cluster 模式、开启认证；只读 state 接口可获取版本与模式。",
    "报告：22 个 Web URL 中多数为登录/SSO 页面，2 个连接异常；各异构管理台 API 尚未采样。"
  ],
  "purpose": [
    "把服务入口可用性、认证边界与产品指纹做成可解释的只读事实，避免把端口开放误当健康或把登录页当业务对象。"
  ],
  "goals": [
    "在 service 下新增 endpoint 子模块，建模服务入口（协议/主机端口引用/TLS/观测时点/可用性/指纹）。",
    "定义健康状态分类：健康可达、可达但需认证、降级/服务缺陷、协议不兼容、超时/连接失败、未知；保留原因类别而不暴露原始敏感响应。",
    "HTTP(S) GET 只读指纹：状态码、重定向链摘要、Server/Content-Type、安全头存在性、登录/SSO/MFA/前端框架等布尔信号、产品名/版本线索（仅来自无认证公开元数据）。",
    "FTP 只读探测：连接横幅与错误分类（如服务端自身缺陷），可选只读能力命令；不读取目录内容与下载文件。",
    "Nacos 仅取公开只读状态元数据（版本、启动模式、认证开关等），不登录、不读取配置或实例业务数据。",
    "服务入口只作为观察对象；与所属主机/服务实例的关系由后端来源引用表达。"
  ],
  "non_goals": [
    "不提交登录表单、不调用 POST/PUT/PATCH/DELETE、不创建会话、不处理验证码或绕过认证、不读取配置/业务数据。",
    "不实现各 Web 管理台登录后的业务 API 适配，不做漏洞扫描、口令猜测、目录爆破或暴力枚举。",
    "不把指纹猜测（如某框架/某版本）当作确定产品版本；未证实只标线索。",
    "不改变 FTP/Nacos 或其他服务配置，不重试已知服务缺陷。"
  ],
  "hard_constraints": [
    "HTTP(S) 仅 GET/HEAD 且不携带业务凭据；只访问显式绑定授权的服务入口 URL；重定向次数、响应体读取上限、超时、并发均有界。",
    "不输出或存储完整响应体、Cookie 值、Token、认证头、页面敏感内容；只存归一状态与布尔/枚举线索。",
    "TLS 校验默认开启；兼容旧 TLS 只能按目标显式配置，不全局降级。",
    "FTP/Nacos 仅使用白名单只读操作；错误消息不得包含凭据或完整远端私有错误正文。",
    "不将登录页标题、HTML 关键词或开放端口升级为已证实的产品/版本；证据与推测分离。"
  ],
  "acceptance": [
    "HTTP 指纹夹具验收：本地合成登录页、SSO 重定向、JSON 错误、超时/连接失败分别得到正确状态与信号，不保存正文与 Cookie 值。",
    "FTP/Nacos 验收：合成 FTP 缺陷错误与 Nacos state 响应得到正确健康/版本/模式/认证开关；不执行登录、不读配置或业务数据。",
    "安全守卫验收：请求方法白名单仅 GET/HEAD（及只读 FTP 握手/白名单查询）；无 POST/登录/枚举；输出无敏感头、Cookie 值、正文或凭据。",
    "降级与门禁验收：权限/认证要求、服务端缺陷、TLS 不兼容、超时、字段缺省可区分；模块父子校验、规则同步、`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 通过；独立评审 PASS 无 blocker。"
  ],
  "execution_items": [
    {
      "title": "设计服务入口对象、健康状态与指纹安全边界",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "新增 endpoint 子模块规则并更新 service 父规则，定义入口身份、健康/缺陷/认证状态、指纹信号字段、仅 GET/横幅/状态白名单与脱敏上限；consistency.py 通过。"
    },
    {
      "title": "实现只读入口探测与归一指纹能力",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "服务父清单挂载 endpoint 子模块；实现 HTTP(S) GET 指纹、TLS 兼容按目标配置、FTP 横幅/错误归一、Nacos 公开 state 只读解析；不读取正文/配置值并输出归一状态。"
    },
    {
      "title": "合成入口夹具与安全守卫测试",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "使用本地合成 HTTP/FTP 响应和 Nacos state 夹具，覆盖登录页/SSO/错误/超时/服务缺陷/字段缺失；断言无写方法、无登录、无敏感输出、超时空闲连接释放。"
    },
    {
      "title": "独立评审与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立 review 核对 服务入口健康模型、只读指纹边界与父子规则 的契约、只读边界、敏感信息、合成夹具、规则同步与测试证据，给出无 blocker 结论；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 全部通过。"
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
      "option": "以 TCP 端口开放或 HTTP 200 直接判为服务健康",
      "why_rejected": "报告已证伪：TCP 可达的 FTP 存在服务缺陷，HTTP 200 多为登录页。"
    },
    {
      "option": "本轮直接为每个 Web 管理台硬编码表单登录",
      "why_rejected": "认证协议异构且报告未采样各 API，易导致脆弱适配和越权；先建立只读入口事实再按产品立卡。"
    }
  ],
  "rule_impact": [
    "project/modules/service/module.json",
    "project/modules/service/children/endpoint/module.json",
    "AGENTS.d/rules/workspace/project/modules/service/service.md",
    "AGENTS.d/rules/workspace/project/modules/service/children/endpoint/endpoint.md"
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
    "先实现无副作用的 GET/横幅/公开 state 观察，保留认证门槛与服务缺陷分类。",
    "ClickHouse、MongoDB、Kafka/ZooKeeper、HAProxy、nginx、Java 应用等只见 OS 进程线索的组件，待二轮只读协议采样后另立服务模块卡。"
  ],
  "open_questions": [
    "本轮仅观察到登录面信号；各 Web 管理台登录后的只读 API 适配需按产品另立卡并用真实只读账号采样。"
  ]
}
```
