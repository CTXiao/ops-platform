<!--
status: accepted
owner: dev
batch: B03
labels: domain, acceptance
priority: p1
updated: 2026-12-16
source: human 2026-12-16：服务器接维验收涉及项目/网段/密码、BMC、OS、检查与巡检
-->

# 服务器接维验收

## 目标

用模块 + feature + flow 表达服务器接维验收全流程。

## 范围

- 包含：BMC 采集、OS 采集、关联、检查、巡检、验收报告。
- 不含：网络设备与云产品验收。

## 验收

- BMC 与 OS 各自有实体和 feature；验收 flow 可执行并出证据链。
- 密码只以 secret 引用出现。

## 关联

- 文档：`domain/server_acceptance.md`
