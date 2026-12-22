# K8s 证书替换编排

- 输入 cluster_id、component、backup_root，按预检、计划、确认、备份、替换、验证推进。
- 只调用能力，不实现证书操作；能力为 `cluster.k8s.cert.replace`。
