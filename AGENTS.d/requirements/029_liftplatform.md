<!--
status: done
owner: lead
batch: B14
labels: project, structure
priority: p1
updated: 2026-12-19
targets: project, workspace
depends: —
scope: project/**, AGENTS.d/project/**, AGENTS.md, .gitignore, AGENTS.d/requirements/**, AGENTS.d/decisions/**, .agents/skills/**, project/tooling/**
source: human 2026-12-19：去掉 project/platform 子目录，project 目录就是项目本身
design: —
decisions: D0024
-->

# 去掉 platform 子目录

## 问题

- `project/platform/` 和 `AGENTS.d/project/platform/` 多一层 `platform`；`project/` 本身就应该代表项目。
- 所有路径、工具根、docs 路由都要同步。

## 目标

- `project/` 直接是项目根：`core/`、`module/`、`flow/`、`tooling/`、`conf/`、`data/`、`bin/`、`00_manifest.json`、`Makefile`。
- `AGENTS.d/project/` 直接是项目维度根：`rules/`、`design/`、`spec/`、`archive/`、`release_*`。
- 删除 `project/platform` 与 `AGENTS.d/project/platform`。

## 非目标

- 不改规则语义与代码逻辑；只改根路径与引用。

## 验收

- 两处 `platform` 子目录不存在；`project/` 与 `AGENTS.d/project/` 结构完整。
- `check.ps1` 全绿；validator 根为 `project`。
- active 引用无 `project/platform`。

## 执行项

- [x] 迁移代码根到 `project/` | owner=lead | 状态=done | 验收=project/core 等存在，platform 不存在
  - 证据：`project/core`、`project/module`、`project/tooling` 等；旧子目录已删除。
- [x] 迁移项目文档到 `AGENTS.d/project/` | owner=lead | 状态=done | 验收=design/spec/archive 在 project 下，platform 不存在
  - 证据：`AGENTS.d/project/{design,spec,archive}`。
- [x] 改工具根、.gitignore、AGENTS.md、卡与 skill 引用 | owner=lead | 状态=done | 验收=active 无旧路径，check.ps1 可跑
  - 证据：validator 根=`project`；`check.ps1` 的 git 根已改；全局引用已替换。
- [x] 全量门禁 | owner=lead | 状态=done | 验收=check.ps1 ok
  - 证据：`check.ps1` ok；requirements=30，decisions=24。

## 关联

- 文档：`AGENTS.md` §2.3、`AGENTS.d/project/`
- 决策：D0024
