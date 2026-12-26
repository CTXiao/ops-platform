<!--
status: done
owner: dev
batch: B56
labels: openstack,cloud,readonly,compute,network
priority: p2
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-26
depends: —
scope: project/modules/openstack,AGENTS.d/rules/workspace/project/modules/openstack
source: human 2026-12-26 08:27：根据报告，整理需求卡；依据 outputs/output_agent/lead/probe_report.md
design: project/modules/openstack/openstack.md
-->

# OpenStack 只读对象模型

## 时间线

### R1 · 2026-12-26 08:27 · human

**原始表达（逐字）**

> 根据报告，整理需求卡

**归纳**

- 背景：human 要求依据现网只读摸底报告整理需求卡。
- 目的：把报告发现的 OpenStack 计算/网络/Masakari 组件线索转化为独立只读对象域需求。
- 要求：建立 OpenStack 只读接入与对象模型，覆盖服务目录、计算/网络/负载均衡/高可用组件摘要。
- 约束：仅认证与 GET 只读；不修改任何 OpenStack 资源，现网深度验证依赖后续只读凭据。

**AI 分析**

```json
{
  "basis": [
    "human R1：根据报告，整理需求卡。",
    "probe_report.md:121-125：21 台运行 nova-compute/neutron-dhcp-agent/ovs-vswitchd/masakari-instancemonitor；ECS-020～021 附近见 neutron-lbaasv2/eslb 组件；仅 OS 包/进程线索，无控制面 API 凭据。",
    "probe_report.md:133：cluster 域仅 k8s 不够，需 OpenStack 对象域；不要都塞进 os。"
  ],
  "judgement": [
    "事实：OpenStack 控制面 API 与版本本轮未读取，仅能确认计算节点/网络代理/LB/Masakari 进程与部分包线索。",
    "推断：应立独立 openstack 域做只读清单，但实现验收先基于合成 API，真实现网联调必须在提供只读凭据后另行采样；不能以进程存在冒充控制面对象。"
  ],
  "impact": [
    "新增 project/modules/openstack 顶层域及规则。",
    "与 cluster.k8s/Ceph 解耦；OS 只提供宿主线索，不成为 OpenStack 模型 owner。"
  ],
  "open": [
    "缺少 OpenStack 只读应用凭据/端点与确切发布版本；第二轮只读采样前不将实现验收等同于现网验证。"
  ]
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：根据报告，整理需求卡。",
    "报告实测线索：21 台主机有 nova-compute、neutron-dhcp-agent、ovs-vswitchd、masakari 等进程；ECS-020～021 见 neutron-lbaasv2 组件；软件包线索只覆盖部分客户端/服务。",
    "现有平台没有 OpenStack 模块，报告只确认到 OS 进程/包层。"
  ],
  "purpose": [
    "将 OpenStack 的计算、网络与高可用资源作为独立对象域建模，避免把云平台细节塞进 OS 或 K8s 模块。"
  ],
  "goals": [
    "新增 openstack 顶层域，定义只读接入（endpoint、region、只读凭据引用）与资源对象模型。",
    "模型覆盖服务目录/版本发现、计算主机与实例摘要、网络代理/网络与端口计数摘要、负载均衡资源摘要、Masakari 高可用主机/告警摘要等可在只读 API 证实的最小集合。",
    "静态身份（平台/发布版本/region/服务端点公开元数据）与运行态（主机/实例/代理/告警状态）分离并标注观测时点。",
    "所有资源仅 GET 查询；认证令牌获取作为唯一允许的认证交换，不改变资源状态；部分权限/服务不可用显式降级。",
    "不使用 OS 进程计数推导控制面资源；不以文档或包名猜发布版本，未取得 API 事实前标未知。"
  ],
  "non_goals": [
    "不执行实例创建/删除/重启/迁移/故障恢复/疏散/调整规格/挂载卷；不写网络、LB、镜像、卷或 Masakari 动作。",
    "不登录云管 Web 前台，不绕过 RBAC，不尝试高权限账号；不读取实例用户数据、密钥、密码或业务配置。",
    "不实现部署、升级、调度、监控告警或前端；不在本卡处理 KVM/libvirt、Ceph、GlusterFS 独立对象域。"
  ],
  "hard_constraints": [
    "只允许身份认证请求与只读 GET API；禁止任何资源写方法或管理动作；分页/查询有界、超时、可取消。",
    "凭据必须由 vault/env/secret/ref 注入，不能写入卡/规则/测试/日志/证据；令牌不得回显。",
    "项目作用域必须在服务端校验，不能跨项目查询未授权资源；认证失败/403 不得换账号重试或降级匿名。",
    "合成 API 夹具不得含现网 endpoint、实例/主机名、项目或用户标识；运行态字段不进静态模型。",
    "若现网只读权限覆盖不足，输出明确缺失，不以进程/包线索填充为已证实事实。"
  ],
  "acceptance": [
    "模型与清单验收：openstack 模块通过清单/命名/规则校验，声明只读接入与至少计算/网络/LB/Masakari 对象/摘要和关系；不包含写能力。",
    "合成夹具验收：模拟服务目录/版本、计算主机/实例、网络代理、LB、Masakari 摘要响应可归一对象/关系并区分静态与运行态；403/部分服务不可用/字段缺失显式降级。",
    "只读安全验收：测试断言资源端仅 GET，认证交换仅获取令牌；令牌/凭据/实例敏感信息不出现在日志/证据/测试；无越权项目查询。",
    "门禁验收：`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 通过；独立评审 PASS 无 blocker；现网真实 API 验证未完成前不得宣称已采集现网对象。"
  ],
  "execution_items": [
    {
      "title": "设计 OpenStack 只读接入、对象范围与权限边界",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "新增 openstack 域规则，定义只读 endpoint/region/凭据引用、对象/关系最小集合、GET 白名单、认证令牌与 RBAC/项目边界、脱敏与降级；consistency.py 通过。"
    },
    {
      "title": "实现 OpenStack 只读兼容层与对象归一",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "创建 openstack 模块清单与后端，实现服务目录/版本与已声明只读资源摘要的归一；所有资源请求 GET-only，令牌不回显，不包含任何写动作。"
    },
    {
      "title": "合成 OpenStack API 夹具与只读/降级测试",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "新增合成服务目录、主机/实例/网络/LB/Masakari 摘要与 401/403/部分不可用夹具和测试，断言归一关系、降级状态、无敏感输出与只读守卫。"
    },
    {
      "title": "独立评审与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立 review 核对 OpenStack 只读范围、RBAC 边界、合成夹具与规则同步 的契约、只读边界、敏感信息、合成夹具、规则同步与测试证据，给出无 blocker 结论；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 全部通过。"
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
      "option": "把 OpenStack 进程与包列表写成完整 OpenStack 对象模型",
      "why_rejected": "进程/包只证明宿主安装线索，不能表达 region、控制面服务、实例/网络/告警等对象与运行态。"
    },
    {
      "option": "本轮直接用管理员账号尝试所有 API 补数",
      "why_rejected": "缺少只读授权与凭据，可能越权或越过人类确认；应先由 human 提供只读访问。"
    }
  ],
  "rule_impact": [
    "project/modules/openstack/module.json",
    "AGENTS.d/rules/workspace/project/modules/openstack/openstack.md"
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
    "先建立只读契约与合成夹具；待授权后按实际只读 API 能力收敛对象集合。",
    "OS 上的 nova/neutron/masakari 进程仅作为宿主线索和后续关系证据。"
  ],
  "open_questions": [
    "缺少 OpenStack 只读应用凭据/端点与确切发布版本；第二轮只读采样前不将实现验收等同于现网验证。"
  ]
}
```
