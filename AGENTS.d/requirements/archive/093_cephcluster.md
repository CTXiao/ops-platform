<!--
status: done
owner: dev
batch: B56
labels: ceph,cluster,storage,readonly,health
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-26
depends: —
scope: project/modules/cluster/module.json,project/modules/cluster/children/ceph,AGENTS.d/rules/workspace/project/modules/cluster/cluster.md,AGENTS.d/rules/workspace/project/modules/cluster/children/ceph
source: human 2026-12-26 08:27：根据报告，整理需求卡；依据 outputs/output_agent/lead/probe_report.md
design: project/modules/cluster/children/ceph/ceph.md
-->

# Ceph 存储集群对象模型

## 时间线

### R1 · 2026-12-26 08:27 · human

**原始表达（逐字）**

> 根据报告，整理需求卡

**归纳**

- 背景：human 要求依据现网只读摸底报告整理需求卡。
- 目的：把报告中 Ceph 的健康、OSD 拓扑与多集群边界差距固化为新模块需求。
- 要求：在 cluster 域新增 Ceph 子模块，只读表达集群健康、mon/mgr/osd/rgw 版本、OSD 拓扑、PG 与容量摘要。
- 约束：只读 CLI 命令；不改 Ceph 配置、CRUSH、OSD、PG 或守护进程。

**AI 分析**

```json
{
  "basis": [
    "human R1：根据报告，整理需求卡。",
    "probe_report.md:115-119：29 台宿主可见 ceph-osd；ECS-066～074 组为同一 Nautilus 14.2.8 集群，HEALTH_OK、216 OSD 全 up、9 host、11648 PG；ECS-046～065 组无控制面权限。",
    "probe_report.md:133：cluster 域需新增 Ceph 模块。"
  ],
  "judgement": [
    "事实：Ceph 是多层级分布式存储集群，单纯 OS 进程计数不能表达 mon quorum、OSD 拓扑、PG/容量与健康；多组 OSD 也不能擅自合并成一个集群。",
    "推断：新增 cluster.ceph 只读能力，用 `ceph --version`、`-s --format json`、`versions --format json`、`osd tree --format json` 等只读命令归一，合成夹具验证。"
  ],
  "impact": [
    "cluster 父清单与规则新增 ceph 子模块。",
    "与 K8s 子模块 scope 不相交可并行；父清单仅本卡新增 ceph。"
  ],
  "open": [
    "第二组 OSD 宿主的只读 Ceph 凭据/可读配置缺失；需运维支持后补测，不在本卡内修改任何配置。"
  ]
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：根据报告，整理需求卡。",
    "报告实测：29 台宿主可见 ceph-osd；一组 9 主机/216 OSD 可读，Nautilus 14.2.8，HEALTH_OK，216 OSD 全 up，11648 PG，mon/mgr/osd/rgw 版本可读。",
    "报告：另一组 20 主机/400 OSD 进程，但控制面凭据/配置不可读，无法确认健康或集群边界。",
    "现有 cluster 域只有 K8s 子树，无 Ceph 对象模型。"
  ],
  "purpose": [
    "让 Ceph 集群的健康、守护角色、OSD 层级拓扑与容量/PG 状态成为独立可管理对象，并与宿主 OS 关系解耦。"
  ],
  "goals": [
    "在 cluster 下新增 ceph 子模块，注册集群、Monitor/Monitor Quorum、Manager、OSD、OSD Tree（root/rack/host/osd）、PG、RGWRadosGW 等对象/摘要。",
    "只读采集集群身份（稳定标识摘要/来源）、健康状态、版本矩阵（mon/mgr/osd/rgw 可不同）、mon/mgr 可用性、OSD 总数/up/in、PG 数量与容量摘要。",
    "归一 OSD 树类型/层级计数、状态与 device_class，保留层级关系；仅依据控制面返回建立集群边界，不按进程数合并。",
    "权限不足、配置不可读、命令缺失、超时、部分 JSON 缺字段显式错误/部分状态；不填充猜测值。",
    "只为只读观测输出对象/关系/证据；不自动落库或驱动修复。"
  ],
  "non_goals": [
    "不执行任何修改：osd create/destroy/pg repair/scrub/scrub 启停、pool 创建/修改/删除、CRUSH 规则修改、mgr module enable/disable、config set、daemon 启停/重启。",
    "不读取 keyring/配置秘密到日志/证据；不读取对象内容/RADOS 数据。",
    "不实现扩容、均衡、告警通知、数据迁移或故障恢复；不做业务性能压测。",
    "不在本卡处理 GlusterFS、NFS、Ceph 客户端挂载点等其它存储对象。"
  ],
  "hard_constraints": [
    "只允许白名单只读命令及其只读子命令；退出码与 stderr 必须检查，管道误报 rc=0 不得当成功。",
    "Ceph 凭据/配置只经引用或受控执行边界，不写明文、不进证据/夹具；访问目标须显式授权。",
    "禁止在权限不足时改用更高权限账号或绕过 keyring；不得修改 conf 来获取状态。",
    "静态版本与运行态健康/容量/PG 分离；集群标识与拓扑只取自同一控制面应答。",
    "合成 JSON 夹具不得包含真实现网 fsid、主机名、地址、bucket/pool 业务名；输出有超时/大小上限。"
  ],
  "acceptance": [
    "正常夹具验收：合成 Nautilus 健康集群 JSON（9 host/216 OSD/11648 PG、全 up、hdd）归一为 Cluster 对象、版本矩阵、健康、OSD 类型/状态计数、PG 与容量摘要。",
    "异常夹具验收：合成 WARN/ERR、OSD down/in、版本不一致、字段缺失、权限拒绝/配置不可读/超时分别得到正确状态或部分结果，不误报健康。",
    "边界与只读验收：命令白名单测试无修改子命令，配置文件/密钥不输出；不同 fsid/集群不合并；进程计数不被当作集群拓扑。",
    "清单与门禁验收：cluster 父清单注册 ceph，父子 ID/规则一致；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 通过；独立评审 PASS 无 blocker。"
  ],
  "execution_items": [
    {
      "title": "设计 cluster.ceph 对象层级、只读能力与多集群边界",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "更新 cluster 父规则并新增 ceph 子规则，定义集群/mon/mgr/osd/osd tree/pg/rgw 对象与关系、只读命令白名单、健康/容量摘要、静态运行态分离与多集群隔离；consistency.py 通过。"
    },
    {
      "title": "实现 cluster.ceph 清单与只读归一能力",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "cluster 父清单注册 ceph 子模块并实现只读能力，解析版本、健康、osd tree、versions、PG/容量摘要；对权限/超时/缺字段显式降级；不包含修改命令。"
    },
    {
      "title": "合成 Ceph 响应夹具与只读/健康测试",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "新增健康/告警/down OSD/版本不一致/权限不足合成 JSON 夹具与表驱动测试；断言对象关系与计数、命令白名单、无敏感标识输出。"
    },
    {
      "title": "独立评审与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立 review 核对 Ceph 对象层级、只读命令、多集群边界与规则同步 的契约、只读边界、敏感信息、合成夹具、规则同步与测试证据，给出无 blocker 结论；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 全部通过。"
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
      "option": "按 OS 上 ceph-osd 进程数量推断一个 Ceph 集群及健康",
      "why_rejected": "报告显示两组 OSD 宿主的控制面可读性不同，进程存在不证明同一集群、健康或拓扑。"
    },
    {
      "option": "先做修复/均衡/池管理能力",
      "why_rejected": "超出本轮只读建模诉求，风险高且应先有准确对象模型。"
    }
  ],
  "rule_impact": [
    "project/modules/cluster/module.json",
    "project/modules/cluster/children/ceph/module.json",
    "AGENTS.d/rules/workspace/project/modules/cluster/cluster.md",
    "AGENTS.d/rules/workspace/project/modules/cluster/children/ceph/ceph.md"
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
    "先以 Ceph 原生格式 JSON 健康/拓扑为最小事实集，不引入写操作。",
    "明确分集群与权限边界，后续补读出的其他集群另记独立 Cluster 对象。"
  ],
  "open_questions": [
    "第二组 OSD 宿主的只读 Ceph 凭据/可读配置缺失；需运维支持后补测，不在本卡内修改任何配置。"
  ]
}
```
