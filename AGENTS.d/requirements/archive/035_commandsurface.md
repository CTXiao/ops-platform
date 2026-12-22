<!--
status: done
owner: lead
batch: B20
labels: docs, commands, roles
priority: p2
targets: agent, workspace, project
updated: 2026-12-19
depends: —
scope: AGENTS.d/workspace/methods/document.md, AGENTS.d/agent/methods/execution.md, AGENTS.d/agent/rules/roles.md, AGENTS.d/project/spec/scaffold.md, AGENTS.d/project/spec/validation.md, AGENTS.d/project/design/association.md, project/tooling/check/check.ps1, project/tooling/check/check.sh
source: human 2026-12-19：继续第四批（命令面与红线收敛）
design: —
decisions: —
-->

# 命令面与红线收敛

## 问题

- 6 份 active 文档以 `make check`/`make index` 为首选命令，但当前 Windows 环境无 make；实际门禁入口是 `check.ps1`、`check.sh`。
- `roles.md` 四个角色段各自重复 Git 禁止项，与 `workspace/rules/git.md` 构成多份副本，任一处改动需同步全改。
- `check.ps1` 与 `check.sh` 的提示语仍写 “make index to regenerate”，与实际命令不符。

## 目标

- 首选命令改为脚本：`project/tooling/check/check.ps1`（Windows）、`project/tooling/check/check.sh`（Linux）；`make` 只作等价备选。
- Git 禁止项收敛到 `git.md`；各角色段只保留本帽特有约束并引用。

## 非目标

- 不改需求卡正文（历史记录不重写）。
- 不删除 `project/Makefile`（保留给 CI/Linux 环境）。

## 验收

1. active 文档中 `make check`/`make index` 不再作为首选；出现时标注为等价备选。
2. `roles.md` 中 Git 禁止项只出现一次定义（`git.md`），各角色段引用它。
3. `check.ps1`、`check.sh` 的提示语指向 `consistency.py --write`。
4. `consistency.py --write` 后 index 新鲜；`check.ps1` 全绿。

## 执行项

- [x] `document.md`/`execution.md` 命令面改脚本优先 | owner=lead | 状态=done | 验收=check.ps1/check.sh 为首选
- [x] `scaffold.md`/`validation.md`/`association.md` 同改 | owner=lead | 状态=done | 验收=make 仅为备选
- [x] `roles.md` Git 禁止项收敛到 `git.md` | owner=lead | 状态=done | 验收=定义唯一，角色段只引用
- [x] `check.ps1`/`check.sh` 提示语修正 | owner=dev | 状态=done | 验收=提示一致性 --write
- [x] 重生成 index 并跑门禁 | owner=lead | 状态=done | 验收=consistency --write 无二次 diff、check.ps1 通过

## 证据

- `consistency.py --write` → `OK requirements=36 decisions=27 designs=2`；重跑无二次 diff。
- `check.ps1`（全量）→ `[check] ok`，退出码 0。
- `check.sh`（Git Bash，go/npm 在 PATH）→ 全量通过，退出码 0；`check.sh -q` 跳过 go/npm。
- `check.sh --bad` → 退出码 2 并打印用法；`bash -n check.sh` 语法通过；go 不在 PATH 时输出 `go not on PATH; on Windows use check.ps1` 并退出 2。
- 自测：临时写入 `AGENTS.d/nope.md` 被报出；`project/tooling/check/check.sh -q` 这类「命令+参数」不再误报。

## 关联

- 前置：032（命令路径修正）、034（卫生清理）。
