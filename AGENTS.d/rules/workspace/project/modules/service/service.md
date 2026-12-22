<!--
status: active
owner: lead
scope: workspace/project/modules/service
enforced_by: review
updated: 2026-12-22
-->
# 基础服务对象

- 基础服务对象归本模块；一个被管服务一个子模块，不为动作拆模块。
- 对象类型固定 `service`；服务实例必须经 `association` 关联到其运行主机。
- 不实现数据库变更、备份恢复等操作类能力；操作走编排包并人工确认。
