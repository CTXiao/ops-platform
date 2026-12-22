<!--
status: active
owner: lead
scope: workspace/project/modules/server/children/bmc
enforced_by: review
updated: 2026-12-22
-->
# BMC 带外管理

- 只负责带外管理面（BMC/IPMI）；不采集 OS 内部、不执行 OS 命令。
- 凭据只允许 `IPMI_PASSWORD` 环境变量配合 `ipmitool -E`；禁止命令行明文、日志回显与输出回填。
- 能力 `server.bmc.inventory`、`server.bmc.associate` 的 owner 固定为本模块。
- 主机关联只写 `association`，`kind` 固定 `bmc_manages_host`；证据放 `evidence_json`。
- 采集结果先落 action 输出摘要；原始输出只在必要时作为 artifact，不写库。
