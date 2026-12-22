<!--
status: active
owner: lead
scope: workspace/project/modules/server
enforced_by: review
updated: 2026-12-22
-->
# 服务器对象

- 服务器硬件对象归本模块；带外管理由 `children/bmc` 负责，OS 由 `modules/os` 负责。
- 对象类型固定 `server`；实例只写 `asset`，扩展只放 `labels_json`。
- 能力 owner 固定为 `server` 命名空间；不声明子模块能力。
