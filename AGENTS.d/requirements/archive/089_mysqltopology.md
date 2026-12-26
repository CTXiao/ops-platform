<!--
status: done
owner: dev
batch: B56
labels: mysql,service,replication,topology,readonly
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-26
depends: —
scope: project/modules/service/children/mysql,AGENTS.d/rules/workspace/project/modules/service/children/mysql
source: human 2026-12-26 08:27：根据报告，整理需求卡；依据 outputs/output_agent/lead/probe_report.md
design: project/modules/service/children/mysql/mysql.md
-->

# MySQL 实例角色与复制拓扑

## 时间线

### R1 · 2026-12-26 08:27 · human

**原始表达（逐字）**

> 根据报告，整理需求卡

**归纳**

- 背景：human 要求依据现网只读摸底报告整理需求卡。
- 目的：把报告中 MySQL 主从角色、复制状态与版本字段差距转为扩展需求。
- 要求：扩展 MySQL 模块的只读观测字段与实例关系，能表达主库/从库、GTID、只读状态和复制健康。
- 约束：只执行只读 SQL；不改写数据、不改变复制状态、不保存业务数据。

**AI 分析**

```json
{
  "basis": [
    "human R1：根据报告，整理需求卡。",
    "outputs/output_agent/lead/probe_report.md:84-91：4 个可达实例形成两对主从；从库 read_only ON、主库 OFF；GTID/ROW/InnoDB；组复制成员 0、无 wsrep。",
    "probe_report.md:132：MySQL 需补角色/复制/GTID/只读状态/schema 规模/版本方言；现有 service.mysql 只有版本与少量变量，identity 为 host_port。"
  ],
  "judgement": [
    "事实：同版本实例可承担不同角色，只有基础版本/端口字段无法表达复制关系与只读语义。",
    "推断：扩展 service.mysql 的只读查询集合并输出角色/关系；拓扑必须由现网应答验证，不能按文档地址分组推断。"
  ],
  "impact": [
    "service.mysql 模块清单、只读能力与测试/规则。",
    "对象关系可被上层编排引用，但本卡不改编排与存储落地。"
  ],
  "open": [
    "当前实测为两对异步 GTID 主从；MGR/Galera 仅需正确识别为不适用或存在，不承诺完整组复制管理。"
  ]
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：根据报告，整理需求卡。",
    "报告实测：4 个可读 MySQL 8.0.99-1 实例构成两对主从，主 read_only OFF、从 ON，GTID/ROW binlog，组复制成员 0 且无 wsrep。",
    "报告：现有 service.mysql 仅输出 version/port 等少量字段，无法表示实例角色与复制关系。"
  ],
  "purpose": [
    "让管理者从只读事实识别 MySQL 实例角色、只读状态和复制健康，而非只看版本与端口。"
  ],
  "goals": [
    "扩展 MySQL 只读观测能力：版本/发行方言、端口、read_only/super_read_only、log_bin/binlog_format/GTID、字符集/引擎等基础配置摘要。",
    "归一复制状态：是否配置复制、IO/SQL 线程状态、延迟、Auto_Position、relay log 概况；识别主/从/独立角色及组复制/wsrep 是否存在。",
    "输出主从关系（源→副本）仅在现网查询证实后建立；不能由凭据绑定范围或地址段推断。",
    "schema/表规模仅取计数与引擎等结构信息；不输出业务库名、表名、行数据或用户账号明细。",
    "对权限不足、语句不支持和部分字段缺失返回明确状态，不把未知当正常。"
  ],
  "non_goals": [
    "不执行任何写入或状态修改 SQL：SET/UPDATE/INSERT/DELETE/DDL/FLUSH/START/STOP/REPLICAOF/CHANGE/RESET/KILL 等。",
    "不管理或搭建主从、切换、备份、监控告警或性能调优。",
    "不采集业务表内容、完整进程 SQL、用户/主机明文或数据量之外的业务指标。",
    "不在本卡处理 Redis、其他数据库或前端展示。"
  ],
  "hard_constraints": [
    "仅允许 SELECT/SHOW 等只读语句并从服务端只读账号执行；语句集固定，不接受客户端任意 SQL。",
    "凭据只用 vault/env/secret/ref 或受控执行边界；密码不得出现在命令行、日志、错误、证据或测试。",
    "查询有连接/读超时、行数上限与取消；不得锁表或执行重查询影响实例。",
    "运行态角色与复制健康不写死进模块定义；静态版本与运行态字段分离。",
    "夹具为合成或脱敏后的结构数据，不含现网主机名、地址、库表名或业务数据。"
  ],
  "acceptance": [
    "角色与拓扑验收：合成夹具覆盖两对主从（不同库/表计数），主/从 read_only 与 GTID 字段解析正确，复制关系只由配置状态证实时生成。",
    "负例验收：合成空复制状态、MGR 成员为 0、无 wsrep、权限不足/部分变量缺失均输出正确角色或显式未知，不误报从库或集群。",
    "只读守卫验收：代码/测试扫描 SQL 集合仅含查询/会话读取类语句，固定语句无写操作；超时/取消/错误不回显凭据。",
    "兼容与门禁验收：原有 version/port 输出及发现/落地测试不回归；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 通过；独立评审 PASS 无 blocker。"
  ],
  "execution_items": [
    {
      "title": "设计 MySQL 只读观测字段与角色关系规则",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "更新 mysql 模块规则，定义静态/运行态字段、只读 SQL 白名单、主从角色判定与关系生成条件、降级与脱敏边界；consistency.py 通过。"
    },
    {
      "title": "扩展 MySQL 能力字段与只读查询",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "扩展 service.mysql 能力/后端与输出模型，按白名单只读查询版本方言、只读状态、GTID/binlog、复制状态、组复制/wsrep 存在与规模计数；保持旧输出兼容并生成经证实的复制关系。"
    },
    {
      "title": "复制形态合成夹具与只读/脱敏测试",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "verify",
      "target": "project",
      "acceptance": "新增两对主从、空复制、权限不足/字段缺失合成夹具与 SQL 白名单/超时测试；断言角色关系、降级状态和无敏感库表/凭据输出。"
    },
    {
      "title": "独立评审与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立 review 核对 MySQL 角色/复制模型、只读 SQL 与规则同步 的契约、只读边界、敏感信息、合成夹具、规则同步与测试证据，给出无 blocker 结论；`go test -count=1 ./...`、`go vet ./...`、`python project/core/internal/build/check/consistency.py`、`python project/core/internal/build/check/gate.py` 全部通过。"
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
      "option": "根据文档地址段或绑定共享关系推断主从",
      "why_rejected": "地址相邻或同账号绑定不证明复制关系；必须以现网只读应答为准。"
    },
    {
      "option": "默认读取业务库表内容以识别用途",
      "why_rejected": "超出模块建模所需并涉及生产数据；只保留结构计数即可。"
    }
  ],
  "rule_impact": [
    "project/modules/service/children/mysql/module.json",
    "AGENTS.d/rules/workspace/project/modules/service/children/mysql/mysql.md"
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
    "先冻结只读 SQL 与角色判定，再扩展归一结构与测试夹具。",
    "以报告的两类主从形态和负例夹具验证，不写入任何现网 MySQL。"
  ],
  "open_questions": [
    "当前实测为两对异步 GTID 主从；MGR/Galera 仅需正确识别为不适用或存在，不承诺完整组复制管理。"
  ]
}
```
