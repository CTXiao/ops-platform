<!--
status: done
owner: dev
batch: B56
labels: os,bclinux,hardware,inventory,arm64
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-26
depends: —
scope: project/modules/os,AGENTS.d/rules/workspace/project/modules/os
source: human 2026-12-26 08:27：根据报告，整理需求卡；依据 outputs/output_agent/lead/probe_report.md
design: project/modules/os/os.md
-->

# OS 多架构资源对象模型

## 时间线

### R1 · 2026-12-26 08:27 · human

**原始表达（逐字）**

> 根据报告，整理需求卡

**归纳**

- 背景：human 要求依据现网只读摸底报告整理需求卡。
- 目的：把报告中 OS 资源层与多架构差异固化为模块扩展需求。
- 要求：扩展 OS 对象的发行版/架构、硬件、网络、存储、内核模块、软件包、服务于监听端口等只读资源模型。
- 约束：以报告脱敏事实为依据；SSH 只读最小命令集，不使用 sudo，不写目标机。

**AI 分析**

```json
{
  "basis": [
    "human R1：根据报告，整理需求卡。",
    "probe_report.md:25-41（OS 实测）、131（差距 3）：71/71 可达主机为 bclinux 21.10；x86_64 57（Hygon 7380）、aarch64 14（Kunpeng-920）。",
    "报告：可见 712 disk、2519 part、286 LVM；接口类型含 ethernet、bond、bridge、veth、tun、dummy、loopback；71 台有 systemd 服务与多类 agent。",
    "现有 os.inventory 仅从 os-release/uname 输出 hostname/os/version/kernel/arch 几条字段。"
  ],
  "judgement": [
    "事实：OS 层是主机、网络、存储、虚拟化与集群组件的交汇证据来源，当前能力过窄且未覆盖 ARM 架构差异。",
    "推断：需将资源分对象/字段归一，保留能力缺失与权限限制的可观测降级，不在 OS 模块里吞并其它领域对象。"
  ],
  "impact": [
    "project/modules/os 及规则；向后兼容现有 os.inventory 输出。",
    "为网络/存储/服务/集群模块提供主机与资源关系，但通过公开契约而非私有表。"
  ],
  "open": [
    "进程/软件包只保留建模所需名称/版本/计数；是否需要特定中间件深度由对应服务域卡片承接。"
  ]
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：根据报告，整理需求卡。",
    "报告实测：71 台可达 OS 全部为 bclinux 21.10；x86_64 57 台 Hygon 7380，aarch64 14 台 Kunpeng-920，CPU 线程与内存多档。",
    "报告：磁盘/LVM/NVMe/SAS、iSCSI/multipath/RDMA、bond/bridge/tun/veth/dummy、systemd 服务、软件包和内核模块均有可建模事实。",
    "现有 os.inventory 只输出 hostname/os/version/kernel/arch 等少量字段。"
  ],
  "purpose": [
    "让 OS 模块真实覆盖现网 Linux 资源层级与异构架构，为上层虚拟化、服务、集群发现提供可靠主机底座。"
  ],
  "goals": [
    "扩展 OS 兼容性声明与归一：bclinux 等发行版、x86_64/aarch64、CPU 型号/核数/线程数、内存总量、systemd、开机进程。",
    "把硬件与 OS 资源建模为主机下对象或归一字段：CPU、内存摘要、块设备/分区/LVM/文件系统/挂载点、NIC 类型与 IP 计数/路由摘要、内核模块摘要。",
    "建模软件与服务层：受限的已安装包/关键组件版本、active/failed systemd 服务、监听端口/进程摘要、运行时与观测 agent；只保留结构事实。",
    "保留原始 os.inventory 兼容输出，新增能力的对象/关系不破坏已有编排与消费者。",
    "对 ARM/x86、命令不存在、输出截断、权限不足、字段缺失做显式降级，并限制命令数量、超时与输出大小。"
  ],
  "non_goals": [
    "不使用 sudo、不安装软件、不写 /etc /var 或临时文件、不启停服务、不读取任意文件内容/进程环境/私钥。",
    "不把 OS 模块扩展成 PostgreSQL/Nginx 等具体服务的完整管理模块；只保留发现线索。",
    "不落库原始 lsblk/rpm/进程全量转储；不引入持续采集调度或前端改造。",
    "不承诺未观测的硬件细节（如 RAID 控制器/内存条）必须从本卡取得；需要时按只读能力另扩展。"
  ],
  "hard_constraints": [
    "采集命令必须来自只读白名单，不能含 sudo、包管理、服务启停、配置写入、kill 或文件修改。",
    "身份字段与运行态字段分离；不把运行时计数写入静态模块定义。",
    "输出必须有界、可取消、超时可控；不得在错误中携带口令或完整敏感输出。",
    "测试夹具只用合成数据，不写现网主机名、IP、序列号、真实软件库清单。",
    "OS 模块只拥有 OS/主机资源；集群/虚拟化/服务对象由各自模块拥有，关系通过契约引用。"
  ],
  "acceptance": [
    "多架构验收：合成夹具分别模拟 x86_64 Hygon 与 aarch64 Kunpeng 的 os-release/uname/lscpu/内存/块设备输出，归一结果正确且架构差异有显式字段。",
    "资源归一验收：夹具断言块设备/分区/LVM/文件系统计数、接口类型分类、路由计数、active/failed 服务、包与内核模块摘要、监听端口；不含原始地址/标识转储。",
    "降级验收：命令缺失、权限不足、输出超长、非零退出返回结构化缺失/部分状态；不得中断其它独立资源项。",
    "兼容与只读验收：原有 os.inventory 输出测试不回归；静态与单测证明无 sudo/写命令；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 通过。",
    "规则与评审验收：OS 规则同次更新；独立评审 PASS 且无 blocker。"
  ],
  "execution_items": [
    {
      "title": "设计 OS 多架构对象、字段分层与命令白名单",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "更新 os 规则，列出资源对象/字段、静态与运行态边界、x86_64/aarch64 差异、只读命令白名单、降级语义和兼容性策略；consistency.py 通过。"
    },
    {
      "title": "扩展 OS 清单、兼容性与归一能力",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "更新 os/module.json 与后端/命令配方，增加多架构资源归一与只读能力；保持现有 os.inventory 兼容输出；所有命令均为白名单只读。"
    },
    {
      "title": "合成双架构夹具与边界测试",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "新增 x86_64 与 aarch64 合成夹具及缺失/截断/非零退出测试，断言归一计数与降级状态；无现网原始数据，无 sudo/写命令。"
    },
    {
      "title": "独立评审与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立 review 核对 OS 资源对象模型、架构兼容、降级与规则同步 的契约、只读边界、敏感信息、合成夹具、规则同步与测试证据，给出无 blocker 结论；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 全部通过。"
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
      "option": "继续用单一大段 os.inventory 文本字段承载全部资源",
      "why_rejected": "不利于对象关系、增量字段、能力缺失与多架构校验，也无法复用于上层模块。"
    }
  ],
  "rule_impact": [
    "project/modules/os/module.json",
    "AGENTS.d/rules/workspace/project/modules/os/os.md"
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
    "先定义资源对象模型与只读命令边界，再实现归一与降级；最后以双架构合成夹具验证。"
  ],
  "open_questions": [
    "进程/软件包只保留建模所需名称/版本/计数；是否需要特定中间件深度由对应服务域卡片承接。"
  ]
}
```
