<!--
status: active
owner: lead
scope: workspace/project/modules/server
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# 服务器对象

- 服务器硬件对象归本模块；带外管理由 `children/bmc` 负责，OS 由 `modules/os` 负责。
- 对象类型固定 `server`；实例只写 `asset`，扩展只放 `labels_json`。
- 能力 owner 固定为 `server` 命名空间；不声明子模块能力。
- BMC 硬件/固件只读投影归 `server.bmc`；父域保持单一 `server` 对象，不新增平行服务器实例类型。Redfish 只读能力与既有 IPMI 采集并存，父规则不放宽任何只读、凭据或人工确认边界。
