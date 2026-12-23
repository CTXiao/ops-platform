<!--
status: active
owner: lead
scope: workspace/project/modules/service/children/mysql/backend
enforced_by: review
updated: 2026-12-23
-->
# backend

- `service.mysql.inventory` 由 `commands/inventory.yaml` 执行；backend 只做加载与注册。
- 密码只经 `MYSQL_PWD` 环境变量传给客户端，禁止写进命令、配方或日志。
- 配方成功后写 mysql 对象：身份为 host:port，禁止按 host 收敛。
- 端口取实际值，未提供时默认 3306；同一主机多实例必须多行。
- asset_id 暂不参与身份，实例与主机的归属关系留关系注册表统一处理。
