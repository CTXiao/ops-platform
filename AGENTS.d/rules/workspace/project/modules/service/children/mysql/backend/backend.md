<!--
status: active
owner: lead
scope: workspace/project/modules/service/children/mysql/backend
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# backend

- 既有 `service.mysql.inventory` 由 `commands/inventory.yaml` 执行；backend 对该配方只做加载与注册，其持久化身份为 host:port，端口取实际值、未提供默认 3306，同一主机多实例必须多行，归属关系留关系注册表统一处理。
- 密码只经进程环境 `MYSQL_PWD` 传给客户端，禁止写进命令参数、配方、日志、错误或输出。
- backend 原生实现 `service.mysql.topology`：只允许 mysql.md 固定的 SELECT/SHOW 只读白名单模板（含源侧 `SHOW REPLICAS`/兼容 `SHOW SLAVE HOSTS`；仅在不支持时回退一次，权限失败/超时/取消不回退），不拼接调用方 SQL，不读取业务行/用户隐私；只读执行有超时/行数/输出上限，失败不切账号，不自动重试写风险语句，超时/取消传播给调用方。输出仅含归一角色/拓扑/计数/状态与安全证据，不含口令、连接串或原始结果集。
