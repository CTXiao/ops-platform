<!--
status: done
owner: dev
batch: B56
labels: redis,service,sentinel,cluster,topology
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-26
depends: —
scope: project/modules/service/module.json,project/modules/service/children/redis,AGENTS.d/rules/workspace/project/modules/service/service.md,AGENTS.d/rules/workspace/project/modules/service/children/redis
source: human 2026-12-26 08:27：根据报告，整理需求卡；依据 outputs/output_agent/lead/probe_report.md
design: project/modules/service/children/redis/redis.md
-->

# Redis 实例、哨兵与集群对象模型

## 时间线

### R1 · 2026-12-26 08:27 · human

**原始表达（逐字）**

> 根据报告，整理需求卡

**归纳**

- 背景：human 要求依据现网只读摸底报告整理需求卡。
- 目的：把报告中 Redis 多种部署形态的建模与只读发现需求固化。
- 要求：在 service 域新增 Redis 模块，表达哨兵组、缓存主从与原生 Cluster 的实例角色、拓扑与健康。
- 约束：只做只读查询；不写键、不改复制/哨兵/集群拓扑，不保存密码。

**AI 分析**

```json
{
  "basis": [
    "human R1：根据报告，整理需求卡。",
    "probe_report.md:93-98：Redis 5.0.14；哨兵组 3 端点（26379+6379），1 主 2 从、quorum=2、共见 2 个其他哨兵；Cluster 6 节点、size=3、16384 槽全 ok。",
    "probe_report.md:132：当前无 Redis 模块。"
  ],
  "judgement": [
    "事实：同一版本 Redis 以哨兵主从与原生 Cluster 两种拓扑运行，对象与关系不同。",
    "推断：应以 service.redis 子模块为唯一 owner，把实例、角色、复制、哨兵、集群与分片作为归一对象；所有拓扑只取自已认证的只读应答。"
  ],
  "impact": [
    "service 父清单/规则与新增 service.redis 子模块。",
    "后续编排可引用 Redis 只读能力；本卡不做写操作与 UI。"
  ],
  "open": [
    "是否需要 Sentinel 认证用户名支持在设计中映射凭据字段；本卡只要求密码/无密码均能安全处理。"
  ]
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：根据报告，整理需求卡。",
    "报告实测：Redis 5.0.14；哨兵端点同时提供哨兵与缓存角色，1 主 2 从，quorum=2。",
    "报告实测：原生 Cluster 6 节点、3 个主分片、3 个从节点，16384 槽全部正常。",
    "当前平台无 Redis 服务模块。"
  ],
  "purpose": [
    "让 Redis 的哨兵、主从缓存与集群拓扑成为可观察、可关联的服务对象，而非仅凭端口或文档名称。"
  ],
  "goals": [
    "在 service 下新增 redis 子模块并注册到父清单/规则，成为 Redis 对象唯一 owner。",
    "定义 Redis 实例身份（host:port）、版本、运行模式（sentinel/standalone/cluster）、角色（sentinel/master/replica/unknown）与观测态健康。",
    "哨兵形态：读取被监控主节点信息、副本数/状态、其他哨兵数量与 quorum；不把哨兵自身当缓存实例。",
    "缓存主从：读取 role、连接副本数、master_link_status、只读状态、复制偏移等结构；建立主从关系。",
    "Cluster：读取 cluster_state、已知节点数、cluster_size、已分配/正常槽数、主从节点统计与各节点角色；建立集群/分片/副本关系。",
    "仅输出 keyspace 库数与结构计数，不读键值、不输出键名或业务数据；认证失败/模式不支持显式分级降级。"
  ],
  "non_goals": [
    "不执行任何写命令：SET/DEL/UNLINK/EXPIRE/FLUSH/CONFIG SET/REPLICAOF/SLAVEOF/CLUSTER MEET/ADDSLOTS/FAILOVER/SENTINEL SET 等。",
    "不读取或存储键值、键名、业务配置全文、ACL 用户明细。",
    "不做自动故障切换、扩缩容、哨兵/集群部署、性能调优或前端。",
    "不通过猜测口令、全范围试密或轮换绕过认证。"
  ],
  "hard_constraints": [
    "只读命令白名单：AUTH（仅认证）、PING、INFO（仅所需 sections）、SENTINEL 只读查询子命令、CLUSTER INFO/CLUSTER NODES、ROLE（如采用）；不得包含任何状态修改命令。",
    "凭据只从受控边界注入；密码不得出现在命令参数日志、错误、证据、测试输出或前端。",
    "认证失败停止重试并显式报错；单凭据只访问其显式绑定的目标，不跨目标试密。",
    "Cluster/Sentinel 拓扑只依据当前只读应答与成员关系，不把文档标签或地址相邻当拓扑事实。",
    "所有连接/读取有超时与输出上限；不执行 KEYS/SCAN/MONITOR/SLOWLOG 等可能读取业务数据或影响性能的命令。"
  ],
  "acceptance": [
    "哨兵夹具验收：合成 3 端点响应能解析 sentinel 实例、1 主 2 从关系、quorum=2、2 个其他哨兵与 master_link_status，keyspace 仅计数。",
    "集群夹具验收：合成 6 节点 3 主 3 从、16384 槽正常响应，输出 Cluster 对象、节点角色计数、槽摘要与副本关系；异常槽状态正确呈现。",
    "认证/负例验收：仅哨兵无密码、缓存需密码错误、未认证、不支持的模式或字段缺失分别返回显式状态，错误不回显密码，不进行重试。",
    "只读与门禁验收：命令白名单测试证明无写/扫描命令；父/子模块清单、命名与规则校验通过；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 通过；独立评审 PASS 无 blocker。"
  ],
  "execution_items": [
    {
      "title": "设计 Redis 多形态对象、关系与只读命令白名单",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "新增 redis 子模块规则并更新 service 父规则，定义实例/哨兵/缓存/集群/分片对象、角色状态、复制与监控关系、认证与只读命令白名单、脱敏与降级；consistency.py 通过。"
    },
    {
      "title": "实现 service.redis 模块与只读能力",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "更新 service 父清单并新增 redis 子模块清单/后端，实现哨兵、缓存主从、Cluster 的只读采集与归一对象/关系；不读取键值，不包含写命令。"
    },
    {
      "title": "多形态合成夹具与认证/只读守卫测试",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "新增哨兵 3 端点、主从缓存、6 节点 Cluster、认证失败/字段缺失/槽异常合成夹具与测试；断言拓扑、角色、计数、错误分类和日志不含密码。"
    },
    {
      "title": "独立评审与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立 review 核对 Redis 多形态模型、认证边界、只读守卫与父子规则 的契约、只读边界、敏感信息、合成夹具、规则同步与测试证据，给出无 blocker 结论；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 全部通过。"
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
      "option": "把哨兵、缓存和集群都建成同一 type 的简单实例列表",
      "why_rejected": "三者角色、关系与健康语义不同，扁平实例无法表达 quorum、主从及槽分片。"
    },
    {
      "option": "用 KEYS/SCAN 或 CONFIG GET 泛化发现",
      "why_rejected": "会接触业务键或返回大量配置/潜在敏感信息，且 KEYS 可能影响性能；建模只需白名单元数据命令。"
    }
  ],
  "rule_impact": [
    "project/modules/service/module.json",
    "project/modules/service/children/redis/module.json",
    "AGENTS.d/rules/workspace/project/modules/service/service.md",
    "AGENTS.d/rules/workspace/project/modules/service/children/redis/redis.md"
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
    "父模块挂载 redis 子模块；先实现只读元数据探测与对象归一，再用多形态合成夹具验证。"
  ],
  "open_questions": [
    "是否需要 Sentinel 认证用户名支持在设计中映射凭据字段；本卡只要求密码/无密码均能安全处理。"
  ]
}
```
