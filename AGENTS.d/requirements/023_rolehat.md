<!--
status: done
owner: lead
batch: B08
labels: process, roles
priority: p1
targets: agent, workspace
updated: 2026-12-19
depends: —
scope: AGENTS.md, AGENTS.d/agent/process/**, .agents/skills/ops-*/SKILL.md, project/platform/tooling/check/status.py
source: human 2026-12-19：角色应作为执行帽/规则约定，由 agent 按任务自动切换；四个角色目录各一个文件太繁琐
design: —
decisions: D0018
-->

# 角色帽子化与角色细则合并

## 问题

- 角色被当成会话身份和准入条件：换角色要新会话或 human 明确指派；多数任务跨 lead/dev/review，human 被迫当调度员。
- 四个 `AGENTS.d/agent/<role>/rules.md` 目录各只有一个文件，结构繁琐。

## 目标

- 角色 = 执行帽（hat）：写范围 + 必跑门禁 + 交接物；由执行会话按步骤声明/切换，不需要 human 指派。
- 四个角色细则合并到 `AGENTS.d/agent/rules/roles.md`，删除 `AGENTS.d/agent/<role>/` 目录。
- 命令与 preflight 校验 hat，不校验会话预设。

## 非目标

- 不取消 review/release 的独立性；高风险变更仍要求独立评审。
- 不改写范围边界本身。

## 约束

- 未声明或未知帽：只读（fail-closed）。
- 实现帽与评审帽不得同一 pass 自批；低风险 self-review 必须标注，高风险（schema/spec/安全/历史）要求独立评审。
- 一个路径同一时间只允许一个写 owner。

## 验收

- `AGENTS.md`、`roles.md`、`execution.md` 不再要求 human 指派或会话固定角色。
- `AGENTS.d/agent/<role>/` 不存在；active 引用指向 `AGENTS.d/agent/rules/roles.md`。
- `/ops-build` 要求 `hat=dev`；`/ops-review`/`publish`/`archive`/`refresh` 对应帽；`status.py --preflight` 用 `--hat`（兼容 `--role`）。
- `check.ps1` 全绿。

## 执行项

- [x] 规则改为帽子语义（AGENTS.md、roles.md、execution.md、workflow.md） | owner=lead | 状态=done | 验收=无“会话角色/换角色需 human”表述
  - 证据：`AGENTS.md` §2.2、`roles.md`、`execution.md`、`workflow.md`。
- [x] 合并四角色细则并删除四个目录 | owner=lead | 状态=done | 验收=目录不存在，引用可解析
  - 证据：`roles.md` 合并四段；`AGENTS.d/agent/<role>/` 已删除。
- [x] 命令与 preflight 改 hat 校验（skills、status.py） | owner=dev | 状态=done | 验收=--hat 通过，--role 兼容
  - 证据：`ops-*` skills + `status.py --hat/--role`。
- [x] 跑全量门禁 | owner=lead | 状态=done | 验收=check.ps1 ok
  - 证据：`check.ps1` ok；manifests=27，requirements=24。

## 关联

- 文档：`AGENTS.d/agent/rules/roles.md`、`execution.md`、`workflow.md`
- 决策：D0018
