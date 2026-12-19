<!--
status: done
owner: lead
batch: B03
labels: docs, structure, governance
priority: p1
targets: workspace
updated: 2026-12-17
source: human 2026-12-17：全量整改目录、决策、生命周期与 manifest
decisions: D0012
-->

# 文档与决策治理整改

## 目标

收敛 status/history/decision/spec/domain 五类残留，建立 requirement/decision/design 三时间轴与生命周期校验。

## 范围

- 包含：目录归属、decision 规范、design 规范、history 归档、scaffold/release 路径、AGENTS.md 减薄、manifest 维度收敛。
- 不含：业务模块实现；新模块仍走各自需求卡。

## 验收

- status/spec/domain/history 不再作为 active 路径；decision 有日期、补零 ID、withdrawn。
- scaffold 不再生成旧路径；validator/consistency 全绿；`make check` 通过。
- 维度 manifest 收敛后，实体 manifest 仍能声明 entry 并通过校验。

## 执行项

- [x] 归档 rule_history，移除 active history 路由 | owner=lead | 状态=done | 验收=AGENTS.md 无 history 目录引用
- [x] 修 scaffold/release 旧路径 | owner=lead | 状态=done | 验收=scaffold 不再生成 status/spec/domain/history
- [x] decision 表加日期、补零 ID、withdrawn、来源与落点 | owner=lead | 状态=done | 验收=consistency.py 校验通过
- [x] 新增 AGENTS.d/decisions/method.md 与 AGENTS.d/project/rules/design.md | owner=lead | 状态=done | 验收=AGENTS.md 路由可解析
- [x] 需求 000/014 建卡，005 补执行项，013 挂源 | owner=lead | 状态=done | 验收=requirements/index.md 新鲜
- [x] AGENTS.md 减薄，规则下沉 | owner=lead | 状态=done | 验收=无重复规则，路由完整
- [x] 维度 manifest 收敛 | owner=lead | 状态=done | 验收=manifest 数 70→28，validator 通过
- [x] 校验器、模板、文档同步 | owner=lead | 状态=done | 验收=make check 通过
- [x] 跑全量门禁并复核 diff | owner=lead | 状态=done | 验收=命令与结果记录在本卡

## 证据

- `python project/platform/tooling/validator/validate.py --root project/platform` → `OK manifests=28 features=9 workflows=2`
- `python -m unittest discover -s project/platform/tooling/validator -p "test_*.py"` → `Ran 9 tests ... OK`
- `python project/platform/tooling/check/consistency.py` → `OK requirements=15 decisions=12 designs=1`
- `powershell -File project/platform/tooling/check/check.ps1` → `[check] ok`

## 关联

- 决策：D0012
- 文档：`AGENTS.d/decisions/method.md`、`AGENTS.d/project/rules/design.md`
