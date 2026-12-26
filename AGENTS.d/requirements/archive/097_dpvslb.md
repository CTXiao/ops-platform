<!--
status: done
owner: dev
batch: B56
labels: dpvs,eslb,lb,readonly,network
priority: p2
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-26
depends: —
scope: project/modules/lb,AGENTS.d/rules/workspace/project/modules/lb
source: human 2026-12-26 08:27：根据报告，整理需求卡；依据 outputs/output_agent/lead/probe_report.md
design: project/modules/lb/lb.md
-->

# DPVS 与 ESLB 负载均衡对象模型

## 时间线

### R1 · 2026-12-26 08:27 · human

**原始表达（逐字）**

> 根据报告，整理需求卡

**归纳**

- 背景：human 要求依据现网只读摸底报告整理需求卡。
- 目的：把报告中 DPVS/ESLB 负载均衡组件线索转为独立只读对象需求。
- 要求：建立 lb 域对象模型，只读表达负载均衡实例、虚拟服务、真实服务器与健康检查摘要。
- 约束：只读元数据/状态；不改 VS/RS/健康检查、不重载进程、不读业务连接数据，现网需另补只读采样。

**AI 分析**

```json
{
  "basis": [
    "human R1：根据报告，整理需求卡。",
    "probe_report.md:37、121-125：ECS-020～021 见 neutron-lbaasv2-agent 等进程；ECS-020～024 附近存在 dpvs-keepalived、eslb 相关包/进程线索，真实 VS/RS 未采样。",
    "probe_report.md:133：需覆盖 DPVS/LB 对象域，不要塞进 os。"
  ],
  "judgement": [
    "事实：本轮只确认 LB/DPVS 组件存在线索，未取得 VS/RS/健康状态；现有模块无 LB 对象。",
    "推断：应立独立 lb 域做只读对象建模，但不能把包/进程或端口当 VS/RS 事实；先合同与合成夹具，现网适配待采样。"
  ],
  "impact": [
    "新增 project/modules/lb 顶层域及规则。",
    "与网络设备卡片086、OpenStack卡片094解耦；LB 对象可能通过关系引用设备/OpenStack 资源。"
  ],
  "open": [
    "DPVS/ESLB 的只读数据接口、权限和版本尚未采样；无样本前不承诺可读取具体全部字段。"
  ]
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：根据报告，整理需求卡。",
    "报告线索：ECS-020～021 可见 neutron-lbaasv2 组件；ECS-020～024 附近存在 dpvs-keepalived/eslb 相关进程与包线索。",
    "报告未采样负载均衡实例、VS/RS、健康检查或连接指标等数据面对象。"
  ],
  "purpose": [
    "将负载均衡控制/数据面组件纳入可管理域，为后续 LB 类功能提供真实只读对象模型，不与网络设备或 OpenStack 混用。"
  ],
  "goals": [
    "新增 lb 顶层域，定义 Load Balancer Instance、Virtual Service、Real Server/Pool Member、Health Monitor、Listener/转发表摘要等对象与关系（以只读接口证实为准）。",
    "只读采集组件类型/版本线索、实例状态、VS 地址族/协议/端口/调度摘要、RS 权重/状态/健康检查结果摘要；不记录敏感后端业务信息超出建模需要。",
    "明确数据来源（DPVS 控制/统计接口、ESLB 组件等），静态配置与运行态统计分离；不同来源不重复建模同一对象。",
    "只读接口不可达、权限不足、版本不支持、超时、部分字段缺失显式降级，不依据进程/端口猜测 VS/RS。",
    "输出对象/关系/证据，不写回配置，不落业务数据。"
  ],
  "non_goals": [
    "不新增/删除/修改 VS、RS、Pool、健康检查、ACL、连接表或权重；不执行 DPVS/ESLB reload/restart、内核模块或网络接口变更。",
    "不抓包、不读取业务连接/会话数据、不查看 TLS 证书私钥。",
    "不实现流量调度、告警、压测或前端；不将网络交换机/防火墙设备纳入 lb 域（属 net）。",
    "不在本卡修改 OpenStack LBaaS/Masakari 控制面；跨对象关系后按契约引用。"
  ],
  "hard_constraints": [
    "只读状态/列表查询白名单；禁止任何变更/重载/启停命令。",
    "凭据/统计 socket 或 HTTP 访问只经受控引用；无权限不提升权限、不重试锁定。",
    "不输出或保存原始会话表、业务连接、密钥、真实后端地址到仓库/日志/夹具。",
    "所有查询有超时、分页/条数上限与取消；敏感字段按白名单投影。",
    "合成夹具不得含现网真实 VS/RS 地址、端口组合、实例名或凭据。"
  ],
  "acceptance": [
    "模型验收：lb 模块清单/规则通过校验；合成响应能归一 Load Balancer、VS、RS/Pool Member、Health Monitor 等对象及关系，静态与运行态分离。",
    "异常验收：无权限/接口不可用/部分字段缺失/超时返回显式状态或部分结果，不生成虚假 VS/RS 或健康状态。",
    "安全验收：测试证明只读白名单，不读取会话/业务数据/私钥，不输出后端地址明文或凭据。",
    "门禁验收：`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 通过；独立评审 PASS 无 blocker。"
  ],
  "execution_items": [
    {
      "title": "设计 lb 域对象、只读接口边界与数据最小化",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "新增 lb 规则，定义实例/VS/RS/健康检查对象与关系、只读接口与命令白名单、静态运行态、降级与脱敏边界；consistency.py 通过。"
    },
    {
      "title": "实现 lb 只读组件能力与归一",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "创建 lb 顶层模块与后端只读能力，按白名单只读查询并归一实例/VS/RS/健康摘要；不包含任何写/重载操作，不读取业务会话或私钥。"
    },
    {
      "title": "合成 LB 响应夹具与只读/脱敏测试",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "新增合成 VS/RS/健康检查/部分失败响应夹具及表驱动测试，断言归一、降级、无敏感标识输出与只读守卫。"
    },
    {
      "title": "独立评审与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立 review 核对 LB 对象模型、只读边界、脱敏与规则同步 的契约、只读边界、敏感信息、合成夹具、规则同步与测试证据，给出无 blocker 结论；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 全部通过。"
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
      "option": "根据监听端口或 DPVS/ESLB 进程推断负载均衡对象",
      "why_rejected": "进程/端口不表达 VS 与 RS 归属、权重、健康状态或实例关系，会造成虚假资产。"
    },
    {
      "option": "实现流量调度或节点摘除等运维能力",
      "why_rejected": "属于写操作且风险高，本轮目标仅为对象建模与只读观测。"
    }
  ],
  "rule_impact": [
    "project/modules/lb/module.json",
    "AGENTS.d/rules/workspace/project/modules/lb/lb.md"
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
    "先定义来源无关的 LB 对象抽象，再以合成夹具实现；二轮只读采样后确定 DPVS/ESLB 具体适配形态。"
  ],
  "open_questions": [
    "DPVS/ESLB 的只读数据接口、权限和版本尚未采样；无样本前不承诺可读取具体全部字段。"
  ]
}
```
