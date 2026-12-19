<!--
status: done
owner: lead
batch: B03
labels: docs, structure
priority: p1
targets: workspace
updated: 2026-12-18
source: human 2026-12-18：AGENTS.md 缩减，按条件访问内容独立到 process 子目录
-->

# AGENTS.md 入口化

## 目标

把 AGENTS.md 压成入口与路由，按条件访问的目录、角色、工作流内容独立到 process。

## 范围

- 包含：AGENTS.md 结构、workspace/roles/workflow 三个条件文档、引用更新。
- 不含：规则内容重写；平台契约语义不变。

## 验收

- AGENTS.md 只留硬边界、路由、默认流程、红线、读写。
- 目录/放置、角色/写范围、完整工作流各有独立文档。
- 所有 active 引用可解析；全量门禁通过。

## 执行项

- [x] 新增 AGENTS.d/workspace/layout.md、roles.md、workflow.md | owner=lead | 状态=done | 验收=AGENTS.md 路由可解析
- [x] 压缩 AGENTS.md 为入口与路由 | owner=lead | 状态=done | 验收=只留硬边界/路由/流程/红线/读写
- [x] 更新 active 文档中的旧章节引用 | owner=lead | 状态=done | 验收=无悬空 AGENTS.md 章节引用
- [x] 重生成 index 并跑全量门禁 | owner=lead | 状态=done | 验收=check.ps1 ok

## 证据

- `AGENTS.md`：74 行，只留硬边界/路由/默认流程/红线/读写。
- `python project/platform/tooling/check/consistency.py --write` → 清单已重生成。
- `powershell -File project/platform/tooling/check/check.ps1` → `[check] ok`。

## 关联

- 文档：`AGENTS.d/workspace/layout.md`、`roles.md`、`workflow.md`
