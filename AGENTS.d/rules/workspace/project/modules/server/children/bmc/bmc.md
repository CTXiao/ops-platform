<!--
status: active
owner: lead
scope: workspace/project/modules/server/children/bmc
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# BMC 带外管理

- 只负责带外管理面（BMC/IPMI）；不采集 OS 内部、不执行 OS 命令。
- 凭据只允许 `IPMI_PASSWORD` 环境变量配合 `ipmitool -E`；禁止命令行明文、日志回显与输出回填。
- 能力 `server.bmc.inventory`、`server.bmc.associate` 的 owner 固定为本模块。
- 主机关联只写 `association`，`kind` 固定 `bmc_manages_host`；证据放 `evidence_json`。
- 采集结果先落 action 输出摘要；原始输出只在必要时作为 artifact，不写库。
- 新增原生只读能力 `server.bmc.redfish.inventory` 与函数 `server.bmc.redfish.collect`：只发 Redfish GET，只访问允许的资源路径/同源链接，视 `Actions`/`@Redfish.ActionInfo` 为只读元数据，永不执行 POST/PATCH/PUT/DELETE 或 Actions。
- Redfish 归一对象：BMC Manager（HDM/iBMC 等实际厂商/型号/固件）、System（供电状态、型号、BIOS、处理器/内存摘要、可选存储/网络/PCIe）、Chassis（机箱/电源/散热/传感器摘要）、FirmwareInventory 及可选日志服务/配置摘要。只声明由观测支持的对象/关系；厂商/型号以 Redfish 应答为准。
- 动态供电/健康/传感器/固件版本与静态机型/序号等字段分离；缺失 `TotalCores` 等字段返回 unknown/partial，不补零。401/403/404/5xx、TLS 校验失败、超时、解析失败与不支持资源均显式分类，单项失败不伪装整机成功。
- TLS 默认严格校验；仅允许对明确输入的单个 BMC 目标显式使用 CA 或证书固定/限定旧 TLS 兼容，禁止全局关闭校验。响应大小、分页、并发、超时受限，不自动重试权限/认证失败，不换账号，不打印 Authorization、Token、口令或原始应答。
- 既有 `server.bmc.inventory`、`server.bmc.associate` 与 IPMI 凭据兼容不变；新增 Redfish 能力 `side_effect=read`，不自动写业务对象或原始数据。
