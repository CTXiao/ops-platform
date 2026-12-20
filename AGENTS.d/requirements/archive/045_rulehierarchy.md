<!--
status: done
owner: lead
batch: B30
labels: governance,rules
priority: p1
hats: lead
actions: design,migrate,verify
targets: workspace
updated: 2026-12-20
depends: —
scope: AGENTS.md, AGENTS.d/rules/**, AGENTS.d/requirements/**
source: human 2026-12-20：layout.md 含父目录规则、父文件含子目录细节、部分内容不是规则
design: —
decisions: —
-->

# 规则层级与规范性收敛

## 背景与原始要求

### 原始表述

- “这个文件中包含了他父目录的规则信息（agents.md） @AGENTS.d/rules/workspace/layout.md”
- “父目录的md文件包含子目录的细节描述”
- “有些信息不是规则，是一些非规则描述。”

### 背景

- `layout.md` 重复 `AGENTS.md` 的工作区根、根白名单、唯一入口，又复制 `project/layout.md` 的 project 根/命名空间。
- `naming.md` 含需求卡、决策 ID、归档文件名等子 scope 细节；`access.md` 含 AI 与 Git 子 scope 规则。
- `principles.md` 复述 SSE、asset、Task/Node/Step 等子 scope 机制。
- 多个规则文件含示例、反例、定义、反模式、输出物等非规则描述。

### 硬约束

- 父 scope 文件只写本 scope 及后代都成立的规则，不写只属于祖先或子 scope 的内容。
- 与 `AGENTS.md` 重复的入口约束只在 `AGENTS.md` 写一次；rules 不复述。
- 规则文件只写判定条件（必须/禁止/只允许/默认）；背景、定义、示例、反例、动机、后果、输出物不属于规则。
- 非规则内容需要保留时放 `requirements/`，否则删除。

### 已否方案

- 保留示例帮助理解：违反“rules 只放规则”，且示例会与代码漂移。
- 把层级规则写进 `AGENTS.md`：入口膨胀，且规则应在 workspace 规则里。

## 结论

- `document/writing.md` 增加层级与规范性规则。
- `layout.md` 只保留 AGENTS.d 规则树语义；project 细节移入 `project/layout.md`。
- `naming.md` 删除需求卡/决策/归档细节；`access.md` 删除 AI/Git 细节；`principles.md` 去掉子 scope 机制。
- 删除 `manifest.md`、`project/naming.md`、`lifecycle.md`、`change.md`、`diagnosis.md`、`decision.md`、`architecture.md`、`runtime/task.md`、`store/association.md` 中的示例/定义/反模式/输出物。

## 规则影响

- 修改 `rules/workspace/layout.md`、`naming.md`、`access.md`、`principles.md`、`document/writing.md`、`document/lifecycle.md`、`requirement/card.md`、`requirement/decision.md`、`agent/change.md`、`agent/diagnosis.md`、`project/layout.md`、`project/naming.md`、`project/manifest.md`、`project/core/architecture.md`、`project/core/runtime/task.md`、`project/core/store/association.md`。
- 移除 `AGENTS.md` 中指向 layout 的细节指针（根白名单由 `AGENTS.md` 自己持有）。

## 读取判定

- 目标：规则文件；hats：lead；动作：规则层级审计。

## 验收

1. `workspace/layout.md` 不含工作区根/根白名单/唯一入口，也不含 project 子 scope 细节。
2. `naming.md`、`access.md`、`principles.md` 不含子 scope 专属规则。
3. 规则文件不再出现“示例/反例/定义/反模式/输出”等非规则段；需要保留的内容已删或移入 requirements。
4. `consistency.py` 与 `check.ps1` 全绿。

## 执行项

- [x] 修正 layout 层级分工 | owner=lead | 状态=done | 验收=workspace 只留规则树，project 细节在 project/layout.md
- [x] 修正 naming/access/principles 越界 | owner=lead | 状态=done | 验收=无子 scope 专属规则
- [x] 清理规则文件非规则内容 | owner=lead | 状态=done | 验收=无示例/定义/反模式/输出段
- [x] 补 writing 层级规则并跑门禁 | owner=lead | 状态=done | 验收=writing 有层级与规范性条款；check.ps1 通过

## 证据

- `workspace/layout.md` 只留规则树与 scope 语义；project 细节移入 `project/layout.md`。
- `naming.md`、`access.md`、`principles.md` 去掉子 scope 专属规则。
- `manifest.md`、`project/naming.md`、`lifecycle.md`、`change.md`、`diagnosis.md`、`decision.md`、`architecture.md`、`runtime/task.md`、`store/association.md` 改为规则句式。
- `consistency.py` → `OK requirements=5 archived=41 ...`；`check.ps1` 全量 → `[check] ok`。

## 未决

- 工具用法（scaffold/validation）是否算规则：当前保留命令行，仅删除示例输出与说明性表格。
