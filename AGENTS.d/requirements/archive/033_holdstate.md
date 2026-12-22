<!--
status: done
owner: lead
batch: B18
labels: governance, status, tooling
priority: p1
targets: project, agent, workspace
updated: 2026-12-19
depends: —
scope: AGENTS.d/requirements/method.md, AGENTS.d/requirements/005_serveracceptance.md, AGENTS.d/requirements/007_execution.md, AGENTS.d/requirements/008_rulematch.md, AGENTS.d/requirements/013_v4compliance.md, AGENTS.d/decisions/decision.md, AGENTS.d/project/spec/validation.md, project/tooling/check/consistency.py, project/tooling/check/status.py
source: human 2026-12-19：继续第二批（状态模型 + 决策账本修正）
design: —
decisions: D0027
-->

# 暂缓状态模型与决策账本修正

## 问题

- 暂缓只写在正文「暂缓说明」，机器不可读：`index.md` 仍把 005/007 列为 B03/B04 的「下一张可执行」，`status.py --preflight` 也放行。
- 决策账本有两处失真：005 关联已 superseded 的 D0001；D0009 标 superseded 却没写继任 ID，违反 `decisions/method.md`。
- 门禁只查 Markdown 链接，不查行内代码路径与 `§` 章节号，失效引用（本批之前修的 `§4.2`、空反引号）长期存活。

## 目标

- 卡头新增 `hold: DNNNN`：index 显示挂起并跳过、status 分组显示、`--preflight` 阻断。
- 修 005 决策引用与 D0009 继任备注。
- `consistency.py` 增行内路径与 `§` 章节号校验，覆盖 active 治理文档。

## 非目标

- 不改 D0015 正文（历史行不改；挂起仍由 D0015 决定）。
- 不新增 `onhold` 状态枚举。

## 验收

1. 005/007/008/013 卡头有 `hold: D0015`；`index.md` 的 B03/B04「下一张可执行」为 `—`，挂起列列出卡号。
2. `python project/tooling/check/status.py --group B03` 显示挂起；`--preflight 005` 退出码非 0。
3. D0009 备注写 `由 D0014 取代`；005 关联不再引用 D0001。
4. 人为构造失效行内路径与未知 `§` 编号时 `consistency.py` 报错（验证后还原）。
5. `consistency.py --write` 后 index 新鲜；`check.ps1` 全绿。

## 执行项

- [x] `hold` 字段解析与校验 | owner=dev | 状态=done | 验收=非法/重复/用错状态时非 0
- [x] index 挂起列并跳过挂起卡 | owner=dev | 状态=done | 验收=B03/B04 下一张可执行为 —
- [x] status 分组显示与 preflight 阻断 | owner=dev | 状态=done | 验收=--group 显示挂起，--preflight 005 非 0
- [x] 行内路径与 § 章节号校验 | owner=dev | 状态=done | 验收=构造的坏引用被报出
- [x] `requirements/method.md` 文档化 hold 与执行准入 | owner=lead | 状态=done | 验收=字段、语义、恢复步骤齐全
- [x] 005/007/008/013 挂 hold 并修 005 关联 | owner=lead | 状态=done | 验收=hold=D0015，关联无 D0001
- [x] D0009 继任备注与 D0027 记录 | owner=lead | 状态=done | 验收=备注含 D0014，D0027 landed
- [x] `validation.md` 补检查项 | owner=lead | 状态=done | 验收=检查内容含文档引用
- [x] 重生成 index 并跑门禁 | owner=lead | 状态=done | 验收=consistency --write 无二次 diff、check.ps1 通过

## 证据

- `consistency.py --write` → `OK requirements=34 decisions=27 designs=2`；重跑无二次 diff。
- `status.py --group B03` → 005/013 显示「挂起 D0015」；`index.md` B03/B04「下一张可执行」为 `—`。
- `status.py --preflight 005` → `[fail] hold 已挂起（hold=D0015）`，退出码 1。
- 自测：临时写入 `AGENTS.d/nonexistent/x.md` 与 `§9.9`，`consistency.py` 报出 2 条错误；还原后恢复全绿。
- `check.ps1` 全量 → `[check] ok`（go test/build、npm build 通过）。

## 关联

- 决策：D0027（暂缓机制）、D0015（暂缓集合）、D0014（009 dropped）。
