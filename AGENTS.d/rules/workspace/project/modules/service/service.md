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
- 单点、主备、小规模集群都只是服务的部署形态，用 `labels_json` 的 `deployment_mode` 区分，不新增对象类型。
- NTP、DNS 等基础服务同样归本模块，用 label 区分共享服务。
- 仅当中间件自身形成独立集群对象（多节点集群、独立生命周期）时，才登记 `service → cluster` 边。
- 不实现数据库变更、备份恢复等操作类能力；操作走编排包并人工确认。
