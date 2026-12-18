<!--
status: accepted
owner: dev
batch: B07
labels: cleanup,extension
priority: p2
updated: 2026-12-18
depends: —
scope: project/platform/extension/example/**
source: human 2026-12-18：009 与 extension 暂缓，移除示例
design: —
decisions: D0014
-->

# 移除 extension 示例

## 目标

移除未成熟的 `extension/example` 示例实体，保留 `extension` 命名空间占位；不实现插件导入与 extension 加载器。

## 范围

- 包含：删除 `project/platform/extension/example/`（`00_manifest.json` 与 `README.md`）。
- 不含：`extension` 命名空间本身、`plugin` 表、`core/plugin` context；这些暂留，等插件需求回来再定。

## 验收

- `project/platform/extension/example/` 不存在；`validate.py` 通过，manifests 由 28 降为 27。
- 除本卡外，active 文档不再引用 `extension/example`；009 为 `dropped`，013 不再有插件项。

## 执行项

- [ ] 删除 extension/example 并跑 validator | owner=dev | 状态=open | 验收=目录不存在，validate.py 通过，manifests=27
- [x] 引用与索引复核 | owner=lead | 状态=done | 验收=除本卡外 active 文档无 extension/example，index 含 022 且 B07 分组可见

## 关联

- 需求：009（dropped）、013（插件项已移除）
- 决策：D0014
