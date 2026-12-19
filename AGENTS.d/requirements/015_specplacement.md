<!--
status: done
owner: lead
batch: B03
labels: docs, structure, execution
priority: p1
targets: workspace, agent
updated: 2026-12-17
source: human 2026-12-17：spec 归位、需求卡规则化、执行命令/skill 边界
-->

# 规范归位与执行边界

## 目标

把平台规范移回 project，把需求卡从模板改为规则，并把卡优先的执行/命令/skill 边界写清楚。

## 范围

- 包含：spec 路径与引用、需求卡规则与模板、执行流程、L3 证据规则、scaffold 行为、项目本地 `ops-*` skill。
- 不含：业务模块实现；spec 内容本身的语义变更。

## 验收

- 新会话只读卡和必读链接即可执行；卡不依赖固定章节。
- `agent/spec` 不再存在；所有 active 引用指向 `project/platform/spec`。
- 执行命令/skill 只带需求号，且工作区 guard 生效。
- `.agents/skills/ops-*` 只被当前工作区发现；模型不可调用，用户可调用。
- 全量门禁通过。

## 执行项

- [x] spec 移回 project/platform/spec 并更新引用 | owner=lead | 状态=done | 验收=active 文档无 agent/spec
- [x] 需求卡改为规则，模板缩为卡头 | owner=lead | 状态=done | 验收=scaffold req 只生成卡头和标题
- [x] 新增 execution.md：卡优先、命令面、skill 工作区边界 | owner=lead | 状态=done | 验收=AGENTS.md 路由可解析
- [x] L3 证据规则写入流程 | owner=lead | 状态=done | 验收=raw 不默认读、按引用检索
- [x] 生成 7 个 `ops-*` 工作区 skill 并验证作用域 | owner=lead | 状态=done | 验收=仅当前工作区发现、模型不可调用、用户可调用
- [x] 跑全量门禁 | owner=lead | 状态=done | 验收=check.ps1 ok

## 证据

- `python project/platform/tooling/validator/validate.py --root project/platform` → `OK manifests=28 features=9 workflows=2`
- `python project/platform/tooling/check/consistency.py` → `OK requirements=16 decisions=12 designs=1`
- `powershell -File project/platform/tooling/check/check.ps1` → `[check] ok`
- `skill ops-build` → `not available for model invocation`，说明 skill 已被发现且仅用户可调用。

## 关联

- 文档：`AGENTS.d/agent/process/requirement.md`、`execution.md`、`AGENTS.d/project/platform/spec/`
