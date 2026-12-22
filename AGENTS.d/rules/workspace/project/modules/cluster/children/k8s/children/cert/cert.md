<!--
status: active
owner: lead
scope: workspace/project/modules/cluster/children/k8s/children/cert
enforced_by: review
updated: 2026-12-22
-->
# K8s 证书

- 证书轮换属高危：能力必须声明 `destructive`，执行必须人工确认。
- 新证书只接受 `vault://`、`env://`、`secret://`、`ref://` 引用；禁止明文私钥进入输入、日志、输出。
- 只做校验、备份、替换与回滚；不生成或导出私钥。
- 能力 `cluster.k8s.cert.replace` 的 owner 固定为本模块。
