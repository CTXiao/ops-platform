<!--
status: accepted
owner: dev
batch: B03
labels: domain, acceptance
priority: p1
targets: project
updated: 2026-12-20
hold: 待范围重写与 lab 确认
source: human 2026-12-16：服务器接维验收涉及项目/网段/密码、BMC、OS、检查与巡检
design: —
-->

# 服务器接维验收

## 目标

用模块 + feature + flow 表达服务器接维验收全流程。

## 暂缓说明

2026-12-18 human 决定：范围需进一步细化，暂不开展，不排期。恢复前先重写范围、验收与执行项，并确认 BMC/OS lab；设计见本卡 `## 设计`，恢复时一并复核。

## 范围

- 包含：BMC 采集、OS 采集、关联、检查、巡检、验收报告。
- 不含：网络设备与云产品验收。

## 设计

> 非绑定设计；binding 规则见 `AGENTS.d/rules/workspace/project/`。恢复时一并复核。

本文只定义“服务器基础设施接维验收”的对象、模块、feature、输入与检查范围，不实现具体采集代码。

### 1. 结论

当前规则可以承载服务器验收，但还不完整：

- `module/server/bmc` 已有 BMC 采集、关联、检查基础。
- `module/os/linux` 尚未创建；OS 采集、检查、巡检没有落点。
- 项目/网段/密码属于工作流输入和凭据引用，不是服务器对象。
- 验收 flow 尚未创建。
- feature 的 `inputs/outputs/config/secrets/permissions/audit` 契约已补充，禁止明文密码。

### 2. 验收项映射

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

### 3. 推荐 flow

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

### 4. feature 契约示例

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

### 5. 补充验收项

- 资产/CMDB 绑定：asset_id、SN、机房、机架、U 位、维保。
- 硬件：BIOS/固件版本、RAID/磁盘、电源、风扇、温度、传感器。
- 网络：管理口/业务口、IP/MAC、VLAN、bond、路由、连通性。
- OS：主机名、OS 版本、内核、CPU/内存/磁盘、用户/服务/进程、包版本。
- 安全：SSH/sudo、密码轮换、SELinux/防火墙、证书、补丁基线。
- 运维：NTP/DNS、监控 agent、备份 agent、日志采集、告警接入。
- 验收证据：命令输出、规则命中、异常项、签字/时间。

### 6. 落地顺序

1. 建 `module/os/linux` 实体，feature：`inventory`、`check`、`inspect`。
2. 在 `module/server/bmc` 增加 feature：`acceptancecheck`、`inspect`。
3. 建 `flow/server/acceptance`，引用上述 feature。
4. 为 secret 引用增加启动校验与审计字段。

以上为设计顺序，不是执行来源；执行项见本卡 `## 执行项`。

## 验收

- BMC 与 OS 各自有实体和 feature；验收 flow 可执行并出证据链。
- 密码只以 secret 引用出现。

## 关联

- 文档：本卡 `## 设计`（非绑定）

## 执行项

- [ ] 建 `module/os/linux` 实体与 inventory/check/inspect feature | owner=dev | 状态=open | 验收=manifest 通过 validator，feature 可解析
- [ ] `module/server/bmc` 增加 acceptancecheck/inspect feature | owner=dev | 状态=open | 验收=feature ID 唯一，维度闭环
- [ ] 建 `flow/server/acceptance` 并串联 BMC/OS/关联/检查/巡检 | owner=dev | 状态=open | 验收=workflow capability 全部可解析
- [ ] secret 引用启动校验与审计字段 | owner=dev | 状态=open | 验收=明文密码被拒绝，审计字段落库
- [ ] 验收 flow 冒烟并产出证据链 | owner=dev | 状态=open | 验收=报告含采集时间、命令、规则命中、失败原因
