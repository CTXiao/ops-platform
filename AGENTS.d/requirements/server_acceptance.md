<!--
status: active
owner: dev
updated: 2026-12-20
scope: server_acceptance
requirements: 005
-->
# 服务器接维验收范围

> 非绑定计划；binding 规则见 `AGENTS.d/rules/workspace/project/`。执行项见 `005_serveracceptance.md`。

本文只定义“服务器基础设施接维验收”的对象、模块、feature、输入与检查范围，不实现具体采集代码。

## 1. 结论

当前规则可以承载服务器验收，但还不完整：

- `module/server/bmc` 已有 BMC 采集、关联、检查基础。
- `module/os/linux` 尚未创建；OS 采集、检查、巡检没有落点。
- 项目/网段/密码属于工作流输入和凭据引用，不是服务器对象。
- 验收 flow 尚未创建。
- feature 的 `inputs/outputs/config/secrets/permissions/audit` 契约已补充，禁止明文密码。

## 2. 验收项映射

| 验收项 | 类型 | 落点 | 当前状态 |
|---|---|---|---|
| 项目信息配置 | flow 输入 | `flow/server/acceptance.inputs.project` | 待建 flow |
| 网段配置 | flow 输入 | `flow/server/acceptance.inputs.network` | 待建 flow |
| 密码配置 | secret 引用 | `secrets: ["vault://..."]`，禁止明文 | 规则已加 |
| BMC 信息采集入库 | feature | `platform.module.server.bmc.inventory` | 已有契约 |
| OS 信息采集入库 | feature | `platform.module.os.linux.inventory` | 待建模块 |
| BMC 与 OS 关联 | feature | `platform.module.server.bmc.associate` | 已有契约 |
| 服务器信息检查 | feature + checks | `platform.module.server.bmc.acceptancecheck` + `platform.module.os.linux.check` | 待补 feature |
| 服务器巡检 | feature | `platform.module.server.bmc.inspect` + `platform.module.os.linux.inspect` | 待补 feature |
| 验收报告/签收 | flow 输出 | `flow/server/acceptance.outputs.report` | 待建 flow |

## 3. 推荐 flow

```text
flow/server/acceptance
  1. validateinputs       project/network/credentials refs
  2. bmcinventory         platform.module.server.bmc.inventory
  3. osinventory          platform.module.os.linux.inventory
  4. associate            platform.module.server.bmc.associate
  5. acceptancecheck      platform.module.server.bmc.acceptancecheck
                          platform.module.os.linux.check
  6. inspect              platform.module.server.bmc.inspect
                          platform.module.os.linux.inspect
  7. report               flow output + evidence
```

- `project` 与 `network` 是 flow 输入参数，不做对象采集。
- `credentials` 只传 `vault://`/`env://`/`secret://`/`ref://` 引用。
- 每个 step 必须可审计，报告保留采集时间、命令、规则命中、失败原因。

## 4. feature 契约示例

```json
{
  "id": "platform.module.server.bmc.inventory",
  "title": "BMC 基础信息采集",
  "mode": "async",
  "progress": "step",
  "dimensions": ["backend", "db", "commands", "queries", "rules", "checks"],
  "inputs": ["project", "network"],
  "outputs": ["bmc_inventory"],
  "config": ["project_id", "network_id"],
  "secrets": ["vault://bmc/credentials"],
  "permissions": ["bmc.read"],
  "audit": ["asset_id", "operator", "started_at", "result"]
}
```

## 5. 补充验收项

- 资产/CMDB 绑定：asset_id、SN、机房、机架、U 位、维保。
- 硬件：BIOS/固件版本、RAID/磁盘、电源、风扇、温度、传感器。
- 网络：管理口/业务口、IP/MAC、VLAN、bond、路由、连通性。
- OS：主机名、OS 版本、内核、CPU/内存/磁盘、用户/服务/进程、包版本。
- 安全：SSH/sudo、密码轮换、SELinux/防火墙、证书、补丁基线。
- 运维：NTP/DNS、监控 agent、备份 agent、日志采集、告警接入。
- 验收证据：命令输出、规则命中、异常项、签字/时间。

## 6. 落地顺序

1. 建 `module/os/linux` 实体，feature：`inventory`、`check`、`inspect`。
2. 在 `module/server/bmc` 增加 feature：`acceptancecheck`、`inspect`。
3. 建 `flow/server/acceptance`，引用上述 feature。
4. 为 secret 引用增加启动校验与审计字段。

以上为设计顺序，不是执行来源；执行项见 `005_serveracceptance.md`。
