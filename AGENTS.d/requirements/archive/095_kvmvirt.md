<!--
status: done
owner: dev
batch: B56
labels: kvm,libvirt,virt,readonly,inventory
priority: p2
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-26
depends: —
scope: project/modules/virt,AGENTS.d/rules/workspace/project/modules/virt
source: human 2026-12-26 08:27：根据报告，整理需求卡；依据 outputs/output_agent/lead/probe_report.md
design: project/modules/virt/virt.md
-->

# KVM 与 libvirt 虚拟化对象模型

## 时间线

### R1 · 2026-12-26 08:27 · human

**原始表达（逐字）**

> 根据报告，整理需求卡

**归纳**

- 背景：human 要求依据现网只读摸底报告整理需求卡。
- 目的：把报告发现的 libvirt/qemu-kvm 线索转化为独立虚拟化只读对象需求。
- 要求：建立虚拟化域对象模型，只读列举宿主机与虚拟机域及其资源/状态摘要。
- 约束：只读 libvirt 元数据；不启停、不迁移、不修改虚拟机或存储，现网访问需另行只读采样。

**AI 分析**

```json
{
  "basis": [
    "human R1：根据报告，整理需求卡。",
    "probe_report.md:31、121-125：ECS-001～010 运行 libvirtd/qemu-kvm，存在多台 guest；ECS-025～045 也运行 qemu-system 与 libvirtd，同时 min 与 OpenStack/K8s 共部署。",
    "probe_report.md:133：需新增 KVM/libvirt 虚拟化对象域，不要塞进 os。"
  ],
  "judgement": [
    "事实：OS 只看到 qemu/libvirtd 进程，无法表达宿主机、虚拟机域、vCPU/内存/磁盘/网卡与运行态关系；且需与 OpenStack 编排的虚机区分来源。",
    "推断：新增独立 virt 域只读 libvirt 元数据；本轮未做 libvirt API 采样，因此实现先采用官方定义对象与合成 XML/JSON 夹具。"
  ],
  "impact": [
    "新增 project/modules/virt 顶层域及规则。",
    "与 OpenStack/K8s/OS 模块解耦；后续可用关系契约关联宿主与编排来源。"
  ],
  "open": [
    "libvirt API 只读访问方式与版本尚未采样；现网验证需运维支持。"
  ]
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：根据报告，整理需求卡。",
    "报告线索：ECS-001～010 可见 libvirtd、virtlogd 与多实例 qemu-kvm；ECS-025～045 可见 qemu-system、libvirtd 与 nova 共部署。",
    "现有平台无虚拟化对象模块，只有 OS 进程线索，无法表达域、vCPU/内存、磁盘/网卡与运行态。"
  ],
  "purpose": [
    "把宿主机与虚拟机域提升为独立只读对象，支撑资源、关系与后续功能完善，而不依赖进程字符串猜测。"
  ],
  "goals": [
    "新增 virt 顶层域，定义 Hypervisor Host（libvirt 节点）与 Guest Domain 对象及关系。",
    "只读采集节点标识/虚拟化类型、libvirt/工具版本线索、Domain 列表与状态、vCPU/内存/机器类型摘要、磁盘卷引用与网络接口引用摘要。",
    "区分 Domain 运行态（running/paused/shutoff）与静态配置；只读返回缺失字段显式降级。",
    "仅使用只读 libvirt 连接与只读查询；不自动接管由 OpenStack/K8s 管理的域，不写回来源或配置。",
    "归一对象/关系/证据，不持久化原始 XML 中主机名、UUID、MAC/IP、磁盘路径等生产标识到仓库或日志。"
  ],
  "non_goals": [
    "不执行 virsh start/shutdown/destroy/reboot/suspend/resume/migrate/save/restore/snapshot/attach/detach/define/undefine/autostart 等变更操作。",
    "不读取 guest 内部/登录 guest，不读取磁盘内容、虚拟机密码、cloud-init 用户数据。",
    "不做宿主机安装、迁移编排、容量调度或前端。",
    "不在本卡实现 OpenStack/Ceph/K8s 对象；只保留可关联引用。"
  ],
  "hard_constraints": [
    "只读连接/查询命令白名单；不得修改 libvirt 连接配置、socket 权限、网络或存储池。",
    "凭据/TLS 引用只经受控边界；默认不尝试高权限；无权限显式返回而不是换方式绕过。",
    "不输出或保存 Domain XML 全文、UUID/MAC/IP/主机名/磁盘路径明文到仓库、日志、证据或测试。",
    "所有遍历有超时、数量/响应大小上限；取消后释放连接。",
    "合成夹具不得含现网标识与真实路径。"
  ],
  "acceptance": [
    "对象夹具验收：合成 libvirt 节点/Domain 元数据能归一 Hypervisor Host、多 Guest Domain 关系、状态、vCPU/内存/磁盘/网卡摘要；静态与运行态字段分离。",
    "负例验收：空连接/权限不足/不可达/字段缺失/超时返回明确状态或部分结果，不伪造 domain 状态。",
    "只读脱敏验收：命令/连接白名单与测试证明无启停/定义/修改调用，输出与夹具不含 UUID/MAC/IP/主机名/路径明文或凭据。",
    "规则与门禁验收：virt 模块清单/规则同步；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 通过；独立评审 PASS 无 blocker。"
  ],
  "execution_items": [
    {
      "title": "设计 virt 域对象、只读连接与脱敏规则",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "新增 virt 规则，定义 Hypervisor Host/Guest Domain 对象与关系、静态/运行态字段、只读查询白名单、无权限降级与脱敏边界；consistency.py 通过。"
    },
    {
      "title": "实现 virt 模块清单与只读归一能力",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "创建 virt 顶层模块与后端只读能力，归一 host/domain 摘要与关系；不包含启停/定义/迁移等写操作，不输出原始 XML 或敏感标识。"
    },
    {
      "title": "合成 libvirt 夹具与只读/脱敏测试",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "新增合成节点与 Domain 元数据夹具，覆盖多域/状态/字段缺失/权限不足/超时；断言归一结果、只读白名单、无 UUID/MAC/IP/路径/凭据泄露。"
    },
    {
      "title": "独立评审与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立 review 核对 KVM/libvirt 对象模型、只读边界、脱敏与规则同步 的契约、只读边界、敏感信息、合成夹具、规则同步与测试证据，给出无 blocker 结论；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 全部通过。"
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
      "option": "继续以 OS 的 qemu-kvm 进程数代替虚拟机对象",
      "why_rejected": "进程计数不表达域身份、状态、资源配置、网络/磁盘关系，也无法与编排来源关联。"
    },
    {
      "option": "用普通 OS 账号尝试提权读 libvirt socket",
      "why_rejected": "会用写权限面换取读数据，违反最小权限与只读边界；应提供只读访问。"
    }
  ],
  "rule_impact": [
    "project/modules/virt/module.json",
    "AGENTS.d/rules/workspace/project/modules/virt/virt.md"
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
    "先以官方 libvirt 元数据模型和只读接口建立契约，再用合成夹具实现。",
    "后续拿到只读采样结果再确认不同版本字段与现网范围。"
  ],
  "open_questions": [
    "libvirt API 只读访问方式与版本尚未采样；现网验证需运维支持。"
  ]
}
```
