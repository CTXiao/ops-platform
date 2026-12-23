<!--
status: active
owner: lead
scope: workspace/project/modules/service/children/mysql/backend
enforced_by: review
updated: 2026-12-23
-->
# backend

- `service.mysql.inventory` 成功后必须写 mysql 对象：身份为 host:port，禁止按 host 收敛。
- 端口取实际值，未提供时默认 3306；同一主机多实例必须多行。
- asset_id 暂不参与身份，实例与主机的归属关系留关系注册表统一处理。
