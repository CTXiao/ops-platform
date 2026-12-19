<!--
status: done
owner: dev
batch: B06
labels: tooling, gate
priority: p1
targets: project
updated: 2026-12-18
depends: 017,018
scope: project/platform/tooling/check/consistency.py, project/platform/tooling/check/check.ps1, project/platform/tooling/check/status.py, project/platform/tooling/scaffold/template/requirement.md, Makefile, AGENTS.d/agent/process/execution.md
source: human 2026-12-18：P1 整理；consistency 不校验阻塞原因/updated、check 无快档（017 分析）
design: —
decisions: —
-->
# 校验与门禁快档增强

## 问题

- `consistency.py` 的 `HEADER` 只认 status/owner/batch/labels/priority/source/decisions/design，`TASK` 只校验 owner/状态/验收，因此 018 新增的 `updated`、`阻塞=` 不会被检查，字段可写可不写。
- `check.ps1` 只有全量档（validate + 单测 + consistency + go test/build + npm build + diff），`/ops-review`、`/ops-status`、发布前置想先判一眼也要跑全套；缺一个只读快档。
- `status.py`（017）输出未完成项时不带阻塞原因，018 落地后字段已可读但无人渲染。

## 目标

- `consistency.py`：卡头 `updated` 必填 + ISO 日期校验；`状态=blocked` 必须带 `阻塞=`；`解除=` 若填必须是 3 位需求号或 `—`；错误信息带文件名与字段名。
- `check.ps1` 增 `-Quick`（validate + validator 单测 + consistency + `git diff --check`，跳过 go/npm）；`Makefile` 增 `quick` 目标。
- `status.py` 未完成项增阻塞原因列：`阻塞=009`、`解除=—`，字段缺失显示 `—`。
- 快档用途写入 `execution.md` 命令面：review/前置判定用 quick，交付用全量。

## 范围

- 包含：`tooling/check/consistency.py`、`tooling/check/check.ps1`、`tooling/check/status.py`（017 产物）、`Makefile`、`execution.md` 命令面。
- 不含：改枚举与状态机、改 `validate.py` 校验、设计表落点机检、决策↔执行项结构化（见未决）。

## 约束

- 018 合入后再启动：新字段尚未迁移时收紧校验会让全仓全红。
- 不改变既有退出码语义：0 通过、非 0 失败；`-Quick` 与全量在 validate/consistency 段输出必须一致。
- 不新增依赖；`updated` 允许历史日期，只校验格式与必填。
- 错误信息定位到文件与字段，不打印整卡内容。

## 验收

1. 删除任一卡的 `updated`，或删掉 blocked 行的 `阻塞=`：`consistency.py` 非 0，报出文件与字段名。
2. `powershell -File project/platform/tooling/check/check.ps1 -Quick` 全绿且 < 15 秒；`make quick` 同效；全量 `check.ps1` 仍绿。
3. `status.py` 在 013 上输出两条阻塞原因（`阻塞=009`/`解除=009`、`阻塞=011`/`解除=011`，取自卡内数据），字段缺失时显示 `—` 且不报错。
4. `-Quick` 仍执行 `git diff --check`；`execution.md` 命令面注明快档与全量的分工。

## 未决

- `updated` 超期告警（> 30 天）是否加：建议不加，先只校验，避免噪声。
- 设计表落点存在性检查与决策↔执行项结构化：本卡不做；前者需先定表格写作约定且解析脆弱，后者需求级 pending 校验已够。

## 必读

- `project/platform/tooling/check/consistency.py`、`project/platform/tooling/check/check.ps1`、`Makefile`。
- `AGENTS.d/requirements/017_statusagg.md`（`collect_status` 接口）。

## 按需

- `project/platform/tooling/validator/test_validate.py`（单测风格参考）。
- `AGENTS.d/agent/process/execution.md`（命令面段落）。

## 不读

- `AGENTS.d/raw/`、历史聊天。

## 执行项

- [x] `consistency.py` 校验 `updated` 与 `阻塞=`/`解除=` | owner=dev | 状态=done | 验收=缺字段时非 0 并定位文件与字段
- [x] `check.ps1 -Quick` 与 `make quick` | owner=dev | 状态=done | 验收=quick 全绿 <15s、全量仍绿
- [x] `status.py` 渲染阻塞原因 | owner=dev | 状态=done | 验收=013 显示 阻塞/解除，缺字段显示 —
- [x] 脚手架模板生成 `depends`/`scope` 占位 | owner=dev | 状态=done | 验收=新卡自动带两字段（`—`），`make check` 绿
- [x] 快档用途写入 `execution.md` 命令面 | owner=lead | 状态=done | 验收=命令面注明 quick 与全量分工
