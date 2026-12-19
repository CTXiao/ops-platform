<!--
status: done
owner: lead
batch: B01
labels: structure, naming
priority: p1
targets: project
updated: 2026-12-17
source: human 2026-12-16：目录只放实体、命名不带分隔符、按命名空间分类
decisions: D0001, D0007
-->

# 平台目录与命名模型

## 目标

把开发根收敛到 project/platform，用命名空间表达类型，用单 token 表达名称。

## 范围

- 包含：目录结构、命名规则、manifest 路径与 ID。
- 不含：运行时功能实现。

## 验收

- 旧概念目录（infra/os/cloud/server）不存在；命名空间固定 5 个。
- 全部 manifest 通过 validator；workflow id 等于 manifest id。

## 关联

- 文档：`AGENTS.d/project/platform/spec/naming.md`、`AGENTS.d/project/platform/spec/manifest.md`、`AGENTS.d/agent/process/workspace.md`
