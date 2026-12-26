<!--
status: active
owner: lead
scope: workspace/project/modules/service/children/mysql
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# MySQL 实例

- 只做实例元数据与状态采集；不做 DDL/DML、备份恢复、主从切换。
- 凭据只走 `MYSQL_PWD` 或 0600 临时 `--defaults-extra-file`；禁止 `--password=` 与明文出现在参数、日志、摘要。
- 能力 `service.mysql.inventory` 的 owner 固定为本模块。
- 主机关联只写 `association`，`kind` 固定 `runs_on`。
- 既有 `service.mysql.inventory` 的版本/端口及配方输出保持兼容；新增原生只读能力 `service.mysql.topology` 输出静态/动态字段分离的实例角色与复制拓扑。
- 允许 SQL 仅限固定白名单的 `SELECT`/`SHOW` 只读查询：版本、端口、read_only/super_read_only、log_bin/binlog_format/GTID 配置、复制源/副本状态与线程状态、源侧 `SHOW REPLICAS`（不支持时仅兼容回退 `SHOW SLAVE HOSTS`）、延迟、Auto_Position、relay log、复制组成员计数、wsrep 可用性、information_schema 中 schema/表数量摘要。禁止 SET/UPDATE/INSERT/DELETE/DDL/FLUSH/START/STOP/REPLICAOF/CHANGE/RESET/KILL 及读取业务行、用户/权限明细或变量内容。
- 角色仅从应答判定为 `primary|replica|relay|standalone|group_replica|unknown`；`primary` 仅在有正向复制证据（源侧确认已连接副本或已证实的下游复制边）且可写/binlog/非组复制条件成立时判定，仅有 `log_bin=ON` 与 `read_only=OFF` 不得判主库；无复制证据的普通独立实例为 `standalone`，证据不足为 `unknown` 并降级。复制边只在状态证据（Source_UUID/Server_Id、线程与 GTID）成立时建立，不用地址、端口或文档推断。MGR/Galera 成员为 0 或无 wsrep 时不得误报存在。
- 权限不足、命令/字段不支持、缺失或畸形显式 `forbidden|unsupported|degraded|unknown`，不补默认主从角色。固定只读账号执行，不在查询失败后换账号；超时取消不自动重复执行写风险查询；证据不含口令、连接串或原始结果集。
