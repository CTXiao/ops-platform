<!--
status: done
owner: dev
batch: B56
labels: glusterfs,storage,nfs-ganesha,samba,readonly
priority: p2
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-26
depends: —
scope: project/modules/storage,AGENTS.d/rules/workspace/project/modules/storage
source: human 2026-12-26 08:27：根据报告，整理需求卡；依据 outputs/output_agent/lead/probe_report.md
design: project/modules/storage/storage.md
-->

# GlusterFS 与融合存储组件对象模型

## 时间线

### R1 · 2026-12-26 08:27 · human

**原始表达（逐字）**

> 根据报告，整理需求卡

**归纳**

- 背景：human 要求依据现网只读摸底报告整理需求卡。
- 目的：把报告中 GlusterFS/NFS-Ganesha/Samba/CTDB 共部署线索转为独立融合存储只读对象需求。
- 要求：建立 storage 域对象模型，只读表达 GlusterFS 集群/卷、NFS-Ganesha 导出与 Samba/CTDB 状态。
- 约束：只读状态查询；不改卷、不启停服务、不读业务文件/密钥，现网 API 需另行采样。

**AI 分析**

```json
{
  "basis": [
    "human R1：根据报告，整理需求卡。",
    "probe_report.md:37、121-125：ECS-008～010 同时出现 glusterd/glusterfs/glusterfsd、ctdbd、ganesha.nfsd、smbd、keepalived、redis-server 等进程，属于融合存储节点。",
    "probe_report.md:133：cluster 域不够，需 GlusterFS/Ganesha/CTDB 等存储对象，不要都塞进 os。"
  ],
  "judgement": [
    "事实：OS 只能看到守护进程，无法表达 Gluster 集群/卷/brick/quorum、NFS 导出与 Samba/CTDB 状态。",
    "推断：新增独立 storage 域承载只读存储对象；本轮未采样 gluster/ctdb/ganesha 管理接口，先按公开只读模型和合成夹具实现，现网验证待补测。"
  ],
  "impact": [
    "新增 project/modules/storage 顶层域及规则。",
    "与 OS、Ceph、libvirt 对象域解耦；卷/导出可后续与宿主/网络建立关系。"
  ],
  "open": [
    "gluster/ctdb/ganesha/smb 管理接口权限与版本尚未采样，需二轮只读补测；现网若不开放只读查询，应归为阻塞而非提高权限。"
  ]
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：根据报告，整理需求卡。",
    "报告线索：ECS-008～010 同时运行 GlusterFS 守护、CTDB、NFS-Ganesha、Samba、keepalived 等进程，为融合存储/共享导出节点。",
    "平台当前无融合存储对象模型，OS 事实仅能说明进程存在。"
  ],
  "purpose": [
    "将融合存储的集群、卷/导出与高可用状态建模为独立只读对象，支撑后续存储类功能完善。"
  ],
  "goals": [
    "新增 storage 顶层域，至少定义 Gluster Cluster/Peer、Volume/Brick、NFS-Ganesha Export、Samba 服务/共享摘要、CTDB 集群节点状态等对象与关系（以只读接口可证实者为限）。",
    "只读采集平台/组件版本、Peer 连接与 quorum 状态、Volume 类型/状态/副本或分散配置摘要、Brick 引用、导出/共享摘要、CTDB 节点角色/状态。",
    "静态配置身份与运行态健康分离；共享/导出只保留类型、数量、协议与访问控制摘要，不读取业务文件、凭据或客户端业务数据。",
    "权限不足、命令/接口缺失、超时、部分节点不可达显式降级；不以进程存在推断集群健康。",
    "归一对象/关系/证据，不输出原始配置、秘钥、客户端地址或业务路径到仓库/日志/夹具。"
  ],
  "non_goals": [
    "不创建/删除/启停/扩展/替换/再平衡 Volume 或 Brick，不启停 CTDB/Samba/Ganesha/Gluster 守护，不改导出/共享配置。",
    "不读写业务共享文件，不修改 ACL/配额/快照，不执行 heal 修复。",
    "不实现性能压测、备份恢复、监控告警或前端；不在本卡处理 Ceph/OS 存储设备对象。"
  ],
  "hard_constraints": [
    "只允许只读状态/列表查询；命令与 API 白名单拒绝任何 volume/peer/pool/CTDB/导出写操作。",
    "不得为读取状态修改配置、重启服务或提升到 root；凭据只经受控引用。",
    "不保存原始配置文件/业务路径/客户端地址/密钥；输出有超时与大小上限。",
    "合成夹具不含现网主机名、地址、卷/业务名称或凭据。",
    "若缺少只读接口，能力返回不支持/无权限状态，不假装采集成功。"
  ],
  "acceptance": [
    "对象模型验收：storage 模块通过清单/命名/规则校验；合成夹具能归一 Peer、Volume/Brick、Export/Share、CTDB 节点状态与关系，静态/运行态分离。",
    "异常降级验收：无权限/接口不支持/Peer 离线/quorum 丢失/字段缺失/超时返回正确部分或错误状态，不误报健康。",
    "只读脱敏验收：测试断言只调用只读查询，无写操作；输出与夹具不含业务路径、客户端地址、密钥或凭据。",
    "门禁验收：`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 通过；独立评审 PASS 无 blocker。"
  ],
  "execution_items": [
    {
      "title": "设计 storage 域融合存储对象、只读探针与脱敏边界",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "新增 storage 规则，定义 Gluster/Export/Share/CTDB 对象与关系、只读查询白名单、可验证/不可验证状态、静态运行态与脱敏边界；consistency.py 通过。"
    },
    {
      "title": "实现 storage 只读组件能力与归一",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "创建 storage 顶层模块，背端按白名单只读查询可由环境证实的 GlusterFS/NFS-Ganesha/Samba/CTDB 摘要并归一为对象/关系；无写操作，不读取业务文件/配置机密。"
    },
    {
      "title": "合成状态夹具与只读/降级测试",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "新增合成 Gluster/CTDB/导出/共享状态响应夹具与测试，覆盖正常、Peer 离线、quorum 丢失、权限不足、接口缺失；断言只读守卫、脱敏与降级。"
    },
    {
      "title": "独立评审与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立 review 核对 融合存储对象模型、只读/降级、脱敏与规则同步 的契约、只读边界、敏感信息、合成夹具、规则同步与测试证据，给出无 blocker 结论；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 全部通过。"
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
      "option": "把 Gluster/Ganesha/CTDB 进程列表当作存储对象模型",
      "why_rejected": "进程存在不表达集群成员、卷/brick 状态、quorum、导出或 CTDB 节点角色，不能支撑后续功能。"
    },
    {
      "option": "在第一轮直接写修复/heal/扩卷能力",
      "why_rejected": "本轮目标补对象模型，且写操作风险高、无现网采样依据。"
    }
  ],
  "rule_impact": [
    "project/modules/storage/module.json",
    "AGENTS.d/rules/workspace/project/modules/storage/storage.md"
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
    "第一阶段设计对象最小集并用合成夹具实现归一；第二阶段在获得只读采样/凭据后再冻结实际命令与字段。"
  ],
  "open_questions": [
    "gluster/ctdb/ganesha/smb 管理接口权限与版本尚未采样，需二轮只读补测；现网若不开放只读查询，应归为阻塞而非提高权限。"
  ]
}
```
