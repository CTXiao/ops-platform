<!--
status: active
owner: lead
scope: workspace/project/modules/service/children/mysql
enforced_by: review
updated: 2026-12-22
-->
# MySQL 实例

- 只做实例元数据与状态采集；不做 DDL/DML、备份恢复、主从切换。
- 凭据只走 `MYSQL_PWD` 或 0600 临时 `--defaults-extra-file`；禁止 `--password=` 与明文出现在参数、日志、摘要。
- 能力 `service.mysql.inventory` 的 owner 固定为本模块。
- 主机关联只写 `association`，`kind` 固定 `runs_on`。
