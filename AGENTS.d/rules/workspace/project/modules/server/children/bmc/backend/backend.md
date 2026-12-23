<!--
status: active
owner: lead
scope: workspace/project/modules/server/children/bmc/backend
enforced_by: review
updated: 2026-12-23
-->
# backend

- `server.bmc.inventory` 成功后必须写 server 对象：身份为去空格并小写的序列号，name 取产品名。
- 序列号为空时不得写对象，必须在 summary 追加 not persisted 说明。
- 采集失败与写库失败都返回错误，不允许只完成一半。
- 原始输出本阶段不落盘；统一落盘由后续配方执行器实现。
