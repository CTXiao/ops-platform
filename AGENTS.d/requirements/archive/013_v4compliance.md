<!--
status: done
owner: lead
batch: B03
labels: compliance, v4
priority: p2
targets: project
updated: 2026-12-21
design: project/core/internal/store/association.md
source: human 2026-12-16：V4 硬规矩是否落地需要可勾选的清单，而不是覆盖度快照；2026-12-18 human 决定暂不开展；2026-12-21 human 决定保留已完成 4 项、删除未完成 6 项并归档
-->

# V4 硬规矩落地

## 目标

把 V4 的 12 条硬规矩中的 10 条（插件项随 009、部署项随 011 暂缓）变成可勾选的验收清单，用勾选状态代替维护覆盖度快照。

本卡是需求卡，不是独立状态快照；能力状态以 manifest、需求卡和本卡执行项为准，不再新建 `status/` 文件。

## 归档说明

2026-12-18 human 决定：V4 清单尚不成熟，暂不开展，不排期、不新建孤儿卡。保留已勾选的 4 条与现有 10 条基线；恢复时重新评估清单范围与剩余项，不按当前勾选状态直接收口。

2026-12-21 human 决定：保留 4 项已完成记录，删除 6 项未完成项，卡转 `done` 并归档；未完成项删除不代表 V4 基线全部覆盖。

## 范围

- 包含：V4 硬规矩的落地判断与证据位置。
- 不含：V4 背景与推导过程（见 `AGENTS.d/rules/workspace/project/_archive/v4_landing_plan.md`）。

## 验收

- 每条保留项都有明确落地状态与证据位置。
- 未完成 6 项已删除，不得据此认定 V4 基线全部覆盖。

## 执行项

- [x] 唯一树状真相源 | owner=lead | 状态=done | 验收=manifest 树 + validator 通过
  - 证据：`project/00_manifest.json`、`tooling/validator`。
- [x] 跨对象编排只引用能力 | owner=lead | 状态=done | 验收=workflow capability 必须解析到 feature
  - 证据：`flow/*/workflow.yaml` + validator。
- [x] 简化关联：树节点 + 资源实例 | owner=lead | 状态=done | 验收=不引入第二套关系模型
  - 证据：`AGENTS.d/rules/workspace/project/core/internal/store/association.md`；`core/store/schema/001_init.sql` 只有 `asset`，无关系表。
- [x] manifest 即手册，改能力同次改 manifest | owner=lead | 状态=done | 验收=validator + schema 强制
  - 证据：`tooling/validator`。

> 插件与部署项分别随 009/011 `dropped`，不计入当前 10 条基线；以后补卡再加回。

## 关联

- 文档：`AGENTS.d/rules/workspace/project/_archive/v4_landing_plan.md`（历史基线）、`AGENTS.d/rules/workspace/project/manifest.md`
