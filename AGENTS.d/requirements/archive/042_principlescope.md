<!--
status: done
owner: lead
batch: B27
labels: governance,rules
priority: p1
hats: lead, dev
actions: design,migrate,implement
targets: workspace,project
updated: 2026-12-20
depends: —
scope: AGENTS.d/rules/**, AGENTS.d/requirements/**, project/tooling/scaffold/**
source: human 2026-12-20：补全局理念；project rules 按工程目录 1:1 镜像
design: —
decisions: —
-->

# 全局理念与 project 规则镜像

## 背景与原始要求

### 原始表述

- “独立性、解耦合、高内聚、异步、唯一性；等等这些全局性的理念，没记录”
- “rules里面的project问题比较大。原本的计划是，按照project工程目录1比1创建目录，每个目录是个层级的scope，所见即所得，不用才猜测名字也不用每次目录变动都要修改子目录清单。”

### 背景

- 041 把规则收敛到 `rules/workspace/`，但只迁了已有规则，没有记录跨 scope 的设计理念。
- 041 在 `rules/workspace/project/` 下建了 `structure/`、`execution/`、`access/` 三个人为分类目录，与 `project/` 不对应。
- 分类目录的名字靠猜；project 目录增删后，映射关系断裂，还要维护目录清单。

### 硬约束

- project 规则目录必须与 `project/` 工程目录 1:1；目录名就是工程目录名。
- 新增/删除 project 目录时，不需要维护任何子目录清单；路径由 `project/` 直接推导。
- 不得用 `structure`、`execution`、`access` 等分类词造目录。
- 全局理念必须落盘为 binding 规则，不只是口头约定。

### 已否方案

- 继续用 `structure/`/`execution/`/`access/` 分类：名字靠猜，project 目录变动后映射断裂。
- 把理念塞进 `AGENTS.md`：入口膨胀，违反 50 行预算。
- 只写理念不写检查：无法判定是否遵守。

## 结论

- 新增 `rules/workspace/principles.md` 记录全局理念，作为所有 scope 的基线规则。
- `rules/workspace/project/` 只镜像 `project/` 目录；project 根级规则直接放 `project/*.md`。
- `structure/layout.md` → `project/layout.md`；`structure/naming.md` → `project/naming.md`。
- `execution/workflow.md` → `project/flow/workflow.md`；`execution/task.md` → `project/task.md`。
- `access/auth.md` → `project/auth.md`；`access/ai.md` → `project/ai.md`。
- 删除 `structure/`、`execution/`、`access/` 空目录。

## 规则影响

- 新增 `rules/workspace/principles.md`。
- 修改 `rules/workspace/layout.md` 的 project 映射段：目录 1:1，不建分类层。
- 移动 project scope 规则文件；`rules/workspace/project/` 下只保留 `flow/`、`tooling/` 等工程目录。
- 同次更新引用：`agent/roles/review/duties.md`、`project/scaffold.md`。

## 读取判定

- 目标：改 `project/<path>` → 读 `rules/workspace/project/<path>` 的祖先链；project 根级规则读 `rules/workspace/project/*.md`。
- hats：lead；动作：规则迁移；提交前读 `rules/workspace/git/`。

## 验收

1. `rules/workspace/principles.md` 存在，覆盖独立性、解耦合、高内聚、异步、唯一性，每条有检查项。
2. `rules/workspace/project/` 下只出现 `project/` 已有的目录名；不存在 `structure/`、`execution/`、`access/`。
3. project 根级规则为 `project/*.md`；`flow/workflow.md` 在 flow scope；`validation.md`、`scaffold.md` 在 project 根 scope。
4. 全仓无旧路径引用（归档历史除外）；`check.ps1` 全绿。

## 执行项

- [x] 新增全局理念规则 | owner=lead | 状态=done | 验收=principles.md 覆盖五项理念且 check_rules 通过
- [x] project 规则改为工程目录 1:1 | owner=lead | 状态=done | 验收=无分类目录、路径可推导、引用已更新、check.ps1 通过
- [x] 修正 scaffold 需求编号越过归档卡 | owner=dev | 状态=done | 验收=编号取 requirements/ 与 archive/ 的最大号 +1

## 未决

- 理念出现 scope 例外时，在子 scope 加严，不修改 `principles.md` 放宽。
