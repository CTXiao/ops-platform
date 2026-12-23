<!--
status: active
owner: lead
scope: workspace/project/modules/server/children/bmc/backend
enforced_by: review
updated: 2026-12-23
-->
# backend

- 采集逻辑只允许放 `commands/inventory.yaml`；backend 只做定位与注册，禁止再写命令与解析。
- `server.bmc.associate` 保持原生实现，只写 association，不采集。
- 注册失败必须返回错误，不允许降级为无声跳过。
- 原始输出本阶段不落盘；统一落盘由后续配方执行器实现。
