<!--
status: active
owner: lead
scope: workspace/project/modules/server/children/bmc/backend
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# backend

- 既有 `server.bmc.inventory` 的 IPMI 配方采集仍只由 `commands/inventory.yaml` 定义；backend 只定位并注册该配方，不复制其命令或解析。
- backend 可原生实现 `server.bmc.associate`（只写 association）与 `server.bmc.redfish.inventory`（仅 GET、白名单路径、严格 TLS、归一硬件/固件对象），后者边界以 `bmc.md` 为准。
- 注册失败必须返回错误，不允许降级为无声跳过。
- 只有既有配方执行器按配方契约落盘并登记原始 artifact；原生 Redfish 不落盘、不返回原始响应，仅输出归一对象、关系、安全证据与显式分类。
