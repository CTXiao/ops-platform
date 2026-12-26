<!--
status: done
owner: dev
batch: B56
labels: network,net,modules,readonly,inventory
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-26
depends: —
scope: project/modules/net,AGENTS.d/rules/workspace/project/modules/net
source: human 2026-12-26 08:27：根据报告，整理需求卡；依据 outputs/output_agent/lead/probe_report.md
design: project/modules/net/net.md
-->

# 网络设备域对象模型与只读能力

## 时间线

### R1 · 2026-12-26 08:27 · human

**原始表达（逐字）**

> 根据报告，整理需求卡

**归纳**

- 背景：human 要求依据现网只读摸底报告整理需求卡。
- 目的：把报告中网络设备域的模型与能力差距固化为可实施、可验收的需求。
- 要求：建立网络设备域对象模型与只读能力，覆盖报告实测的厂商、层级与字段。
- 约束：以报告脱敏事实为依据；只做只读查询，不把现网原始数据入库或写入仓库。

**AI 分析**

```json
{
  "basis": [
    "human R1：根据报告，整理需求卡。",
    "probe_report.md:54-80（网络设备实测）、127-134（差距 1、6）：57/60 取到真实厂商型号版本，53/57 取到接口表；覆盖华为、新华三、中兴、锐捷、迪普，含路由器、交换机、堆叠、防火墙、IPS、WAF、抗DDoS。",
    "现有 project/modules 下无网络设备模块；报告指出当前只有 system 的 network_device 凭据类型，无对象树与采集能力。"
  ],
  "judgement": [
    "事实：文档品牌与实际屏幕识别基本一致，但设备角色与命令方言多样，单一“交换机”模型不够。",
    "推断：应先建立 net 域契约、设备身份与多级只读对象，再用合成夹具按厂商方言验证；真实设备数据只作为脱敏采样证据。"
  ],
  "impact": [
    "新增 project/modules/net 模块树与对应规则目录。",
    "凭据类型与来源仍由后端模块声明并投影，不与 system 现有类型形成第二来源。",
    "后续接入配置、发现与编排可引用 net 能力，但需要另行立卡。"
  ],
  "open": [
    "各厂商拆成独立 adapter 还是共享方言实现，由设计项决定；不改变本卡的只读验收。"
  ]
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：根据报告，整理需求卡。",
    "报告实测：60 个授权网络设备中 57 个成功识别实际厂商与型号；覆盖 5 家厂商、路由器/交换机/防火墙/IPS/WAF/抗DDoS 等角色。",
    "报告实测：53/57 取到接口表；命令分 display/show 两套方言，部分旧设备需兼容 SSH 算法与分页。",
    "当前平台无网络设备对象模块，仅有 network_device 凭据类型。"
  ],
  "purpose": [
    "让网络设备成为平台一等可管理域，以真实设备身份、硬件层级和只读状态为基础完善模块与功能。"
  ],
  "goals": [
    "建立顶层 net 域，作为网络设备对象、身份、层级、厂商差异与能力契约的唯一 owner。",
    "定义可由现网应答识别的设备身份：实际厂商、产品族/型号、软件版本、补丁、可选序列号等，并保留来源与观测时点。",
    "声明多级对象：网络设备→机箱/槽位/板卡→接口/聚合→VLAN/路由/邻居/告警/资源摘要；按证据可扩展层级。",
    "建立只读能力最小集：版本与型号、设备/板卡、接口状态、聚合、LLDP/路由/告警/CPU 内存摘要；不支持的命令显式降级。",
    "按实际应答选择厂商方言与命令能力，不把文档品牌、型号、角色当作现网事实。",
    "只读输出归一为对象、关系与证据，不自动写入业务库或直接执行接维落地。"
  ],
  "non_goals": [
    "不实现配置下发、重启、复位、保存配置、账号/ACL 修改或任何设备写操作。",
    "不在本卡深入防火墙策略语义、WAF 规则、会话/数据面统计；本轮报告未采样这些深度。",
    "不实现真实设备自动发现、编排落地、前端页面或业务库持久化。",
    "不把现网屏幕输出、地址、主机名、序列号或凭据写入仓库、日志或测试夹具。"
  ],
  "hard_constraints": [
    "网络能力只允许查询类命令；生产命令集中不得出现配置模式、提交、保存、回滚、重启、清空或复位指令。",
    "凭据只通过 vault/env/secret/ref 引用或受控执行边界注入，不进模块清单、日志、证据、测试或报告。",
    "所有示例与夹具必须是合成的或不可逆脱敏的，并带明确合成标识。",
    "单目标执行必须有超时、输出上限、并发限制；失败不得自动跨设备猜口令或重试到锁定。",
    "模块 ID、目录与能力命名遵守 naming 与父子继承规则；同一契约只有一个非 adapter owner。",
    "不修改其它模块既有高风险能力；如发现必须共用 core 的缺口，另立卡处理。"
  ],
  "acceptance": [
    "清单与构建验收：新 net 模块通过平台模块清单/构建校验，父子 ID、目录、版本、能力、兼容性与凭据声明合法；既有启用模块清单与构建不回归。",
    "身份解析验收：合成夹具覆盖华为、新华三、中兴、锐捷、迪普五类 CLI 方言，能断言实际厂商/型号/软件版本/补丁；未知或格式异常输出返回显式不确定结果，不猜测。",
    "对象层级验收：夹具至少断言设备、机箱/槽位或板卡（有则解析）、物理/逻辑接口、聚合接口的分类与数量，以及版本、接口、LLDP、路由/资源摘要等声明能力输出对象/关系。",
    "只读与降级验收：能力命令白名单测试通过，不支持的厂商子命令返回可用/不支持状态而非导致整机采集失败；无写命令、无原始输出落库。",
    "规则与门禁验收：对应规则同次新增或更新；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 通过；独立评审 PASS 且无 blocker。"
  ],
  "execution_items": [
    {
      "title": "设计 net 域对象模型、方言与能力边界",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "新增 net 模块规则，定义对象层级、设备身份字段、只读能力清单、display/show 方言映射、能力降级与凭据声明；明确与既有 system 凭据类型的单一来源关系；consistency.py 通过。"
    },
    {
      "title": "实现 net 模块清单与只读能力",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "创建 net 顶层模块及必要子模块/适配器声明，注册版本/身份、接口/聚合、LLDP/路由/资源摘要等只读能力，输出归一对象/关系/证据；模块清单校验与构建通过。"
    },
    {
      "title": "合成方言夹具与只读守卫测试",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "为五类厂商方言提供合成夹具及表驱动测试，断言身份、接口类型与能力降级；静态扫描/单测证明生产命令无配置写入类指令；测试不包含现网原始地址、主机名、序列号或凭据。"
    },
    {
      "title": "独立评审与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立 review 核对 net 域清单、只读能力、方言夹具与规则同步 的契约、只读边界、敏感信息、合成夹具、规则同步与测试证据，给出无 blocker 结论；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 全部通过。"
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
      "option": "继续把网络设备字段放进 system 凭据扩展或 os 模块",
      "why_rejected": "网络设备是独立被管对象，有独立厂商、硬件层级与只读状态；塞进凭据或 OS 会形成跨对象耦合与第二来源。"
    }
  ],
  "rule_impact": [
    "project/modules/net/module.json",
    "AGENTS.d/rules/workspace/project/modules/net/net.md"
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
    "先定义设备族/角色、身份和层级的最小通用对象，再声明厂商方言与只读能力。",
    "用报告中的五类方言构造合成输出夹具验证解析与降级，后续真实设备联调另循只读授权。",
    "将凭据类型、来源与能力映射由模块声明投影，不新增前端本地枚举。"
  ],
  "open_questions": [
    "各厂商拆成独立 adapter 还是共享方言实现，由设计项决定；不改变本卡的只读验收。"
  ]
}
```
