<!--
status: active
owner: lead
scope: workspace/project/modules/cloud/children/blockstorage
enforced_by: review
updated: 2026-12-22
-->
# 块存储订单

- 只读订单与卷信息用于核对；不做开通、退订、扩容、挂载。
- token 只走环境变量并以 Bearer 头发送；禁止进入 URL、日志、错误信息与输出摘要。
- 能力 `cloud.blockstorage.order` 的 owner 固定为本模块。
- 订单与卷、卷与主机的关联只写 `association`，`kind` 固定 `order_contains_volume`、`volume_attached_to_host`。
