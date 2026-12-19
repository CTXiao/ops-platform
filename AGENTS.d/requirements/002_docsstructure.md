<!--
status: done
owner: lead
batch: B01
labels: docs
priority: p1
targets: workspace
updated: 2026-12-16
source: human 2026-12-16：docs 命名歧义、README 双入口、平台文档平铺无分类
-->

# 文档体系与唯一入口

## 目标

文档收敛为 AGENTS.md 唯一入口 + AGENTS.d 按用途分类。

## 范围

- 包含：目录、路由表、角色规则、文档状态机。
- 不含：业务规则内容本身。

## 验收

- 不存在第二入口或 README 索引。
- AGENTS.d 内所有路径引用可解析；无编号前缀分类。

## 关联

- 文档：`AGENTS.d/workspace/document.md`、`AGENTS.d/workspace/layout.md`、`AGENTS.md` §2
