<!--
status: dropped
owner: lead
batch: B03
labels: security
priority: p2
targets: project
updated: 2026-12-18
source: human 2026-12-16：凭据在服务器/网络/登录都有，问如何区分
decisions: D0015
-->

# 凭据集中管理

## 目标

凭据值集中管，类型由模块声明，绑定集中存，使用走审计。

## 范围

- 包含：`core/security` 与 credential/binding/audit 模型。
- 不含：各协议登录实现。

## 验收

- 同一概念只有一套表和一套轮换/审计；模块不建凭据目录。
- feature 只声明 secrets 引用，禁止明文。

## 关联

- 文档：`AGENTS.d/project/platform/spec/manifest.md` feature.secrets

## 状态说明

2026-12-18 human 决定：删除，不实现凭据模型；005 的 secret 项随 005 暂缓。以后需要时新开卡，不复活本卡。
