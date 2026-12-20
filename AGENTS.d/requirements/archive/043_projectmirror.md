<!--
status: done
owner: lead
batch: B28
labels: governance,rules
priority: p1
hats: lead, dev
actions: migrate,implement,verify
targets: workspace,project
updated: 2026-12-20
depends: —
scope: AGENTS.d/rules/**, AGENTS.d/requirements/**, project/tooling/check/**
source: human 2026-12-20：rules project 不是 1:1；core/ai、api、shell、cmd、store、module、flow、data 等目录没有对应 scope
design: —
decisions: —
-->

# project 规则目录全量镜像

## 背景与原始要求

### 原始表述

- “似乎并不是1:1。比如core的目录在哪里，core里面ai、api、shell、cmd、store等等目录的在哪里？module、flow、data等等目录在哪？这一部分你是如何思考？不应给还是没想到？”

### 背景

- 042 只给“已有规则的目录”建 scope，`core/`、`core/ai`、`core/api`、`core/shell`、`core/cmd`、`core/store`、`module/**`、`flow/**`、`data/` 等都没有对应规则目录。
- 结果：规则树只满足“路径可推导”，不满足“目录可见、所见即所得”；新增规则时仍要判断目录是否存在。
- 041/042 的“不建空目录”与“1:1 镜像”冲突；本次明确以 1:1 优先。

### 硬约束

- 每个受 Git 跟踪的 `project/` 目录，在 `rules/workspace/project/` 下必须有同名目录。
- 空 scope 必须保留，用 `.gitkeep` 占位；`.gitkeep` 不是规则。
- 规则目录不得出现 `project/` 中不存在的目录（`_archive/` 除外）。
- 新增/删除 project 目录时，只增删同名规则目录，不维护任何子目录清单。

### 已否方案

- 只给有规则的目录建 scope：不可见，仍需猜。
- 维护一份目录清单文件：project 目录变动要改清单，违背原始要求。
- 只在文档里写推导规则、不落目录：不可见。

## 结论

- 全量镜像 `git ls-files project` 推导出的目录集合。
- 空 scope 放 `.gitkeep`；有规则的目录直接放 `.md`。
- `consistency.py` 增加双向校验：project 目录缺规则 scope 即失败；规则目录无对应 project 目录即失败（`_archive/` 除外）。
- `layout.md` 明确：镜像目录不受“不建空目录”限制。

## 规则影响

- 修改 `rules/workspace/layout.md` 的 AGENTS.d 段：增加全量镜像与 `.gitkeep` 例外。
- 修改 `project/tooling/check/consistency.py`：新增 `check_project_mirror`。
- 新增 `rules/workspace/project/**` 镜像目录与 `.gitkeep`。

## 读取判定

- 目标：改 `project/<path>` → 读 `rules/workspace/project/<path>/` 与祖先链。
- hats：lead（规则）、dev（consistency）；动作：迁移与实现。

## 验收

1. `project/` 每个受控目录在 `rules/workspace/project/` 有同名目录；`core/ai`、`core/api`、`core/shell`、`core/cmd`、`core/store`、`module/**`、`flow/**`、`data/` 均可见。
2. 规则目录没有 `project/` 不存在的目录（`_archive/` 除外）；`structure/`、`execution/`、`access/` 不存在。
3. 删除任一镜像目录后 `consistency.py` 失败；恢复后通过。
4. `check.ps1` 全绿。

## 执行项

- [x] 全量创建镜像 scope 与 `.gitkeep` | owner=lead | 状态=done | 验收=规则目录集合与 project 目录集合一致
- [x] consistency 增加镜像双向校验 | owner=dev | 状态=done | 验收=缺目录/多目录均报错
- [x] 更新 layout 规则与镜像校验说明 | owner=lead | 状态=done | 验收=规则写明 1:1 与 .gitkeep 例外

## 证据

- project 受控目录 75 个，规则镜像目录 75 个；`consistency.py` → `OK requirements=5 archived=39 ...`。
- 删除 `rules/workspace/project/module/cloud/blockstorage/backend` 后报 `rule scope missing`，恢复后通过。
- `check.ps1` 全量 → `[check] ok`。

## 未决

- 镜像是否包含 `project/bin`、`project/data` 等运行目录：当前包含（它们有 00_manifest.json，属受控目录）。
