<!--
status: done
owner: lead
batch: B31
labels: governance,rules
priority: p1
hats: lead
actions: design,migrate,verify
targets: workspace
updated: 2026-12-20
depends: —
scope: AGENTS.md, AGENTS.d/rules/**, AGENTS.d/requirements/**
source: human 2026-12-20：rules 目录自身规则未记录，应放 workspace 下 rule 目录；document 目录不合理
design: —
decisions: —
-->

# rules 自身规则与 document scope 收敛

## 背景与原始要求

### 原始表述

- “rules目录本身的规则似乎没有记录，应该在workspace目录下一个rule目录，里面放。”
- “document目录的存在不合理。应该是workspace层级的scope或者部分分散到其他子目录scope。”

### 背景

- 规则树语义（目录=scope、文件=规则、继承、建目录）现在写在 `layout.md`，但 `layout` 不是规则系统的 subject。
- `document/` 把“文档”当成一个目录 scope；文档是跨领域产物，不是一个 subject 子树。
- `document/writing.md` 实际只约束规则文件写法，应归规则系统；`lifecycle/archive` 是 workspace 级文档规则。

### 硬约束

- rules 自身的规则必须放 `rules/workspace/rule/`。
- `document/` 目录必须删除；文档规则放在 workspace 级或分散到所属 scope。
- 父 scope 不写子 scope 细节。

### 已否方案

- 保留 `document/`：把跨领域文档误当 subject。
- 规则树语义留在 `layout.md`：layout 只是工作区放置，不是规则系统。

## 结论

- 新增 `rule/scope.md`：目录=scope、文件=规则、继承、建目录与分类目录禁令。
- 新增 `rule/writing.md`：规则文件写法、规范性、预算、单一来源。
- 新增 `rule/naming.md`：规则文件命名。
- 新增 workspace 级 `document.md`：文件头、状态、对象生命周期、变更分级、归档。
- `layout.md` 只保留工作区放置；`naming.md` 删除规则文件命名（移入 `rule/naming.md`）。

## 规则影响

- 新增 `rules/workspace/rule/` 三个文件与 `rules/workspace/document.md`。
- 删除 `rules/workspace/document/`。
- 修改 `layout.md`、`naming.md`；更新引用。

## 验收

1. `rules/workspace/rule/` 存在 scope/writing/naming；规则树语义不在 `layout.md`。
2. `rules/workspace/document/` 不存在；`document.md` 为 workspace 级文档规则。
3. 引用全部更新；`consistency.py` 与 `check.ps1` 全绿。

## 执行项

- [x] 新增 rule scope 并迁移规则树/写作/命名 | owner=lead | 状态=done | 验收=rule/ 三文件就位，layout 不再写规则树
- [x] 解散 document 目录并合并 workspace 级 document.md | owner=lead | 状态=done | 验收=document/ 删除，document.md 生效
- [x] 更新引用并跑门禁 | owner=lead | 状态=done | 验收=consistency 与 check.ps1 通过

## 证据

- `rules/workspace/rule/`：scope.md、writing.md、naming.md；`layout.md` 只留工作区放置。
- `rules/workspace/document/` 已删除；`document.md` 承载文件头、状态、对象生命周期、变更分级、归档。
- `AGENTS.md` 基线加入 `rule/*.md`；archive 动作指向 `document.md`。
- `consistency.py` → `OK requirements=5 archived=42 ...`；`check.ps1` 全量 → `[check] ok`。

## 未决

- 对象生命周期表是 workspace 级还是分散到各对象规则：当前留 document.md，避免重复。
