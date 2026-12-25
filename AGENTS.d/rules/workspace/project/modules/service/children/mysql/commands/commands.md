<!--
status: active
owner: lead
scope: workspace/project/modules/service/children/mysql/commands
enforced_by: review
updated: 2026-12-23
-->
# commands

- 文件名取能力短名：`service.mysql.inventory` 对应 `inventory.yaml`。
- 只使用 mysql 客户端与 MYSQL_PWD 环境变量，禁止把密码写进命令。
- 输出按制表符 table 解析，首行字段供 emit 引用。

