<!--
status: done
owner: dev
batch: B56
labels: bmc,server,redfish,hardware,firmware
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-26
depends: —
scope: project/modules/server,AGENTS.d/rules/workspace/project/modules/server
source: human 2026-12-26 08:27：根据报告，整理需求卡；依据 outputs/output_agent/lead/probe_report.md
design: project/modules/server/children/bmc/bmc.md
-->

# 服务器 BMC Redfish 与硬件固件对象

## 时间线

### R1 · 2026-12-26 08:27 · human

**原始表达（逐字）**

> 根据报告，整理需求卡

**归纳**

- 背景：human 要求依据现网只读摸底报告整理需求卡。
- 目的：把报告中服务器 BMC 的 Redfish、厂商与硬件固件对象差距转为可验收需求。
- 要求：扩展 server.bmc 的协议、厂商、权限适应与机箱/固件等子对象模型。
- 约束：以报告脱敏事实为依据；只读 GET，不改 BMC、固件、电源或凭据。

**AI 分析**

```json
{
  "basis": [
    "human R1：根据报告，整理需求卡。",
    "probe_report.md:43-52（BMC 实测）、130（差距 2）：78/78 BMC 通过 Redfish 只读成功；64 台为 H3C HDM/Redfish 1.5，普通账号可读；14 台为 RCSIT/Huawei iBMC3/Redfish 1.0.2，普通账号不足、表内管理员成功。",
    "报告：旧 BMC 固件需要按目标启用兼容 TLS；固件清单 H3C 组 6 项、iBMC 组 23 项，System 链接含 Processors/Memory/Storage/NetworkInterfaces/PCIeDevices 等。"
  ],
  "judgement": [
    "事实：server.bmc 现有 IPMI recipe 不能覆盖实际两类 BMC 的可读对象深度；Redfish 是共同入口但版本、OEM、字段与权限不同。",
    "推断：需以 Redfish 为只读传输扩展 server.bmc，用合成响应夹具区分 HDM 与 iBMC3 形态；兼容 TLS 仅限按目标选择。"
  ],
  "impact": [
    "project/modules/server（父与 server.bmc 子模块）及规则。",
    "新增只读能力与归一对象；现有 IPMI 采集保持兼容。",
    "凭据适用性元数据可在本卡声明并由后续访问模型卡消费。"
  ],
  "open": [
    "BMC 管理对象实际需要采集的最小字段集合在实现期由模型评审冻结；本卡以报告观察到的类别为上限，不外推未读资源。"
  ]
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：根据报告，整理需求卡。",
    "报告实测：78 个 BMC 全部通过 Redfish GET 取到事实；存在 H3C HDM/Redfish 1.5 与 RCSIT Huawei iBMC3/Redfish 1.0.2 两类实现。",
    "报告：HDM 普通权限可读；iBMC3 普通账号权限不足，需表内管理员账号才能读取。",
    "现有 server.bmc 仅声明 IPMI/ipmitool 配方与基础 server 对象，缺少 Redfish、机箱、固件、供电、热管理、磁盘等对象。"
  ],
  "purpose": [
    "充分利用现网 BMC 已有的 Redfish 只读入口，把服务器硬件、固件和运行态信息提升为可管理对象模型。"
  ],
  "goals": [
    "在 server.bmc 下增加 Redfish 只读传输与能力，同时保留现有 IPMI 能力的兼容边界。",
    "声明并归一 BMC Manager、System、Chassis 等对象及关系：BMC 管理主机、机箱承载设备、固件属于 BMC/机箱/主板等。",
    "覆盖报告实测的两类实现：H3C HDM 与 RCSIT Huawei iBMC3；厂商、型号、固件、能力以实际 Redfish 应答为准。",
    "采集静态身份/固件版本与运行态（电源、健康、处理器/内存摘要、存储、网络、PCIe、电源、散热、日志服务引用）并标注观测语义。",
    "字段缺失时显式降级：如处理器摘要缺 TotalCores 时最多下钻对应集合；权限不足、协议错误、不支持资源分别返回可分类错误。",
    "正常 TLS 校验为默认；仅对报告确认的旧 BMC 目标按配置启用兼容 TLS 范围，不全局降级。"
  ],
  "non_goals": [
    "不调用 Redfish 的 POST/PATCH/PUT/DELETE 或任何 Actions；不做开关机、重启、指示 LED、引导覆盖、虚拟介质挂载、固件升级、改密。",
    "不实现硬件指标持续采集调度、告警推送或业务库落地。",
    "不读取或保存业务数据、日志正文、序列号明文到日志/证据/仓库；不复制真实 Redfish 响应作为夹具。",
    "不替换或删除原有 IPMI 配方，不在本卡改浏览器前端。"
  ],
  "hard_constraints": [
    "Redfish 能力必须 GET-only，并对允许的只读资源路径采用白名单；Actions 链接仅作为元数据声明，不执行。",
    "凭据只接受引用或执行边界解密；认证失败不得自动重试到锁定、不得尝试未绑定账号、不得自动改密。",
    "兼容 TLS 必须显式按目标配置且仅作用于该连接；默认安全校验不得被全局关闭。",
    "响应大小、分页/成员遍历、超时与并发必须有界；错误消息不得回显口令、Token 或 Authorization 头。",
    "合成夹具必须来自规范/自造，不含现网唯一标识；现有 server.bmc 清单校验与 IPMI 测试保持通过。"
  ],
  "acceptance": [
    "模型清单验收：server 父模块及 server.bmc 声明包含 Redfish 传输、设备/管理器/机箱/固件等对象与关系，模块清单与构建校验通过。",
    "夹具解析验收：合成 HDM 与 iBMC3 响应能归一管理器型号/固件、System 制造商/型号/电源/BIOS/处理器内存摘要、Chassis 类型/成员链接、固件清单名称与版本；摘要缺省时按声明降级。",
    "只读守卫验收：测试断言传输层只发出 GET；敏感信息不出现在日志、错误、证据、测试输出；兼容 TLS 只通过显式配置命中。",
    "异常分类验收：401/403/404/5xx、TLS 握手失败、字段缺失、成员读取部分失败分别返回明确状态；部分成功不被标为完整成功。",
    "规则与门禁验收：受影响规则同步更新；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 通过；独立评审 PASS 且无 blocker。"
  ],
  "execution_items": [
    {
      "title": "设计 server.bmc Redfish 对象与只读安全规则",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "更新 server 相关规则，定义 Redfish 传输、对象/关系、静态与运行态字段、GET-only 白名单、按目标兼容 TLS、权限与失败分类；consistency.py 通过。"
    },
    {
      "title": "实现 Redfish 只读传输与归一对齐能力",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "扩展模块清单与后端实现，注册 Redfish 只读能力；合成响应归一 Manager/System/Chassis/Firmware 等对象与关系，缺失字段按声明降级；保留 IPMI 现有行为。"
    },
    {
      "title": "合成夹具、只读守卫与取消/超时测试",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "新增 HDM/iBMC3 合成夹具与表驱动测试；测试验证仅 GET、超时/取消生效、403/401/TLS 失败分类、日志无凭据无标识；不含现网原始响应。"
    },
    {
      "title": "独立评审与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立 review 核对 server.bmc Redfish 对象、只读安全与规则同步 的契约、只读边界、敏感信息、合成夹具、规则同步与测试证据，给出无 blocker 结论；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 全部通过。"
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
      "option": "只扩展 IPMI 配方字段",
      "why_rejected": "现网两类 BMC 的深度对象与固件清单均在 Redfish 模型中，IPMI 配方不足以表达机箱/固件/摘要等结构与静态运行态分层。"
    },
    {
      "option": "全局关闭 TLS 校验以兼容旧固件",
      "why_rejected": "会削弱所有目标的安全性；应按目标显式配置兼容范围。"
    }
  ],
  "rule_impact": [
    "project/modules/server/module.json",
    "project/modules/server/children/bmc/module.json",
    "AGENTS.d/rules/workspace/project/modules/server/server.md",
    "AGENTS.d/rules/workspace/project/modules/server/children/bmc/bmc.md"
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
    "先定义对象与静态/运行态属性语义，再实现 Redfish GET-only 客户端和归一结构。",
    "以合成 HDM/iBMC3 形态夹具验证，后续现网只读采证另按授权运行。"
  ],
  "open_questions": [
    "BMC 管理对象实际需要采集的最小字段集合在实现期由模型评审冻结；本卡以报告观察到的类别为上限，不外推未读资源。"
  ]
}
```
