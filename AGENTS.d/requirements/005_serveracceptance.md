<!--
status: accepted
owner: dev
batch: B03
labels: domain, acceptance
priority: p1
targets: project
updated: 2026-12-20
hold: D0015
source: human 2026-12-16：服务器接维验收涉及项目/网段/密码、BMC、OS、检查与巡检
design: —
decisions: D0015
-->

# 服务器接维验收

## 目标

用模块 + feature + flow 表达服务器接维验收全流程。

## 暂缓说明

2026-12-18 human 决定：范围需进一步细化，暂不开展，不排期。恢复前先重写范围、验收与执行项，并确认 BMC/OS lab；`AGENTS.d/requirements/server_acceptance.md`（非绑定计划），恢复时一并复核。

## 范围

- 包含：BMC 采集、OS 采集、关联、检查、巡检、验收报告。
- 不含：网络设备与云产品验收。

## 验收

- BMC 与 OS 各自有实体和 feature；验收 flow 可执行并出证据链。
- 密码只以 secret 引用出现。

## 关联

- 文档：`AGENTS.d/requirements/server_acceptance.md`（非绑定计划）
- 决策：D0007、D0015

## 执行项

- [ ] 建 `module/os/linux` 实体与 inventory/check/inspect feature | owner=dev | 状态=open | 验收=manifest 通过 validator，feature 可解析
- [ ] `module/server/bmc` 增加 acceptancecheck/inspect feature | owner=dev | 状态=open | 验收=feature ID 唯一，维度闭环
- [ ] 建 `flow/server/acceptance` 并串联 BMC/OS/关联/检查/巡检 | owner=dev | 状态=open | 验收=workflow capability 全部可解析
- [ ] secret 引用启动校验与审计字段 | owner=dev | 状态=open | 验收=明文密码被拒绝，审计字段落库
- [ ] 验收 flow 冒烟并产出证据链 | owner=dev | 状态=open | 验收=报告含采集时间、命令、规则命中、失败原因
