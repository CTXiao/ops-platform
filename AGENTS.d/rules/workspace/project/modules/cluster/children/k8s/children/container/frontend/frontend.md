<!--
status: active
owner: lead
scope: workspace/project/modules/cluster/children/k8s/children/container/frontend
enforced_by: review
updated: 2026-12-22
-->
# frontend

- 展示镜像、requests/limits、挂载、状态、重启次数、上次终止原因。
- 日志只读；下载走 artifact，不得拼接文件路径。
