<!--
status: done
owner: lead
batch: B17
labels: docs, consistency, cleanup
priority: p1
targets: agent, workspace, project
updated: 2026-12-19
depends: —
scope: AGENTS.md, AGENTS.d/agent/rules/roles.md, AGENTS.d/agent/methods/execution.md, AGENTS.d/workspace/methods/document.md, AGENTS.d/requirements/method.md, AGENTS.d/decisions/method.md, AGENTS.d/decisions/decision.md, AGENTS.d/project/spec/scaffold.md, project/tooling/scaffold/scaffold.py, AGENTS.d/requirements/017_statusagg.md, AGENTS.d/requirements/018_cardformat.md, AGENTS.d/requirements/019_gatecheck.md, AGENTS.d/requirements/020_preflight.md, AGENTS.d/requirements/021_groupdelivery.md
source: human 2026-12-19：认可检查报告第一批修复（路由/章节引用/空反引号/登记顺序/状态权限/多值规则/scaffold/方法字段）
design: —
decisions: —
-->

# 文档一致性修正（第一批）

## 问题

- 路由失真：`AGENTS.md` §2.1 把“命名”指向 §2.3，但 §2.3 没有命名规则。
- 章节引用失效：`roles.md` 引用了 `AGENTS.md` 中不存在的旧章节号（4.2、3.3）。
- 全局替换残留：017–021 的「不读」留下空反引号，`AGENTS.d/raw/` 删除后没有清理。
- 登记顺序冲突：`AGENTS.md` §2.3 要求先登记 `roles.md`，`roles.md` 要求先改 `AGENTS.md`。
- 状态权限冲突：`execution.md` 允许执行会话更新卡状态，`roles.md` 规定需求状态只由 lead 写。
- 规则互斥：`document.md` 禁止逗号分隔多值，卡头 `targets/labels/depends/scope` 恰恰使用逗号。
- 状态词表缺项：`document.md` 的状态表没有设计文档使用的 `superseded`。
- 工具越界：`scaffold.py` 的 `doc` 仍生成 `agent/process` 与顶层 `archive`，后者违反 `AGENTS.md` §2.3。
- 文档与代码不一致：`scaffold.md` 的 release 落点写成 `project/`，代码写 `AGENTS.d/project/`。
- 必填字段漏项：`requirements/method.md` 未列 `targets`，`decisions/method.md` 未列 `target`，校验器却强制。

## 目标

- 修正上述 10 处失真；不改目录结构，不改规则语义。

## 非目标

- 不处理暂缓卡的机器可读状态，不做跨文件去重合并（留第二批）。

## 验收

1. `AGENTS.md` 命名路由指向 `AGENTS.d/project/spec/naming.md`；active 文档无旧章节号引用。
2. 017–021 的「不读」无空反引号。
3. 路径登记只有一种顺序：先 `AGENTS.md` §2.3，再 `roles.md` 写范围。
4. `execution.md` 与 `roles.md` 的需求状态权限表述一致。
5. `document.md` 多值规则与卡头格式一致，状态表覆盖 `superseded`。
6. `scaffold.py` 的 `doc` 只接受 `agent|spec|design`；release 落点在文档与代码中一致。
7. `requirements/method.md` 含 `targets`，`decisions/method.md` 含 `target`。
8. `consistency.py --write` 后 index 新鲜，`check.ps1` 通过。

## 执行项

- [x] 修 `roles.md` 章节引用与登记顺序 | owner=lead | 状态=done | 验收=无旧章节号，登记顺序唯一
- [x] 修 017–021 空反引号并同步 updated | owner=lead | 状态=done | 验收=无空代码段
- [x] 修 `AGENTS.md` 命名路由 | owner=lead | 状态=done | 验收=路由指向 naming.md
- [x] 修 `execution.md` 状态权限表述 | owner=lead | 状态=done | 验收=与 roles.md 一致
- [x] 修 `document.md` 多值与状态规则 | owner=lead | 状态=done | 验收=与卡头、design.md 一致
- [x] 修 `requirements/method.md`/`decisions/method.md` 必填字段与命令路径 | owner=lead | 状态=done | 验收=含 targets/target，命令在工作区根可执行
- [x] 修 `scaffold.py` doc 类型 | owner=dev | 状态=done | 验收=不再生成 process/archive
- [x] 修 `scaffold.md` kind 与 release 落点 | owner=lead | 状态=done | 验收=与代码一致
- [x] 重生成 index 并跑门禁 | owner=lead | 状态=done | 验收=consistency --write 无 diff、check.ps1 通过

## 证据

- `python project/tooling/check/consistency.py --write` → `OK requirements=33 decisions=26 designs=2`；重跑无二次 diff。
- `powershell -NoProfile -File project/tooling/check/check.ps1 -Quick` → `[check] ok`（manifests=27 features=9 workflows=2）。
- `powershell -NoProfile -File project/tooling/check/check.ps1` 全量 → `[check] ok`（go test/build、npm build 通过）。
- `git diff --check` 通过；改动见本卡 `scope`，新增本卡与 index 重生成。

## 关联

- 检查报告：2026-12-19 会话结论（第一批 1–8 项）。
