---
name: ops-build
description: 从需求卡执行开发；仅当前工作区。
disable-model-invocation: true
user-invocable: true
---
# ops-build

仅当前工作区。共享契约：`AGENTS.d/agent/methods/execution.md`；需求规则：`AGENTS.d/requirements/method.md`。

本 skill 只定义命令入口与额外约束，不复制 `AGENTS.d/agent/methods/execution.md` 的步骤。

## 输入

- 用户消息中 `/ops-build` 后的第一个 token 是需求号；缺失即停。
- 不接受自由文本需求；需求正文必须在卡里。

## 启动

- 执行 `AGENTS.d/agent/methods/execution.md` 的启动检查。
- 本命令额外要求：执行会话声明帽子 `dev`（`hat: dev`）；卡为 `accepted`/`doing`、无 `hold`、且至少一个未完成执行项。
- 启动前跑 `python project/tooling/check/status.py --preflight <NNN> --hat dev`；非 0 即停并按输出原因处理。
- 建议独立会话；当前会话有探索历史则先开新会话。

## 执行

- 按 `AGENTS.d/agent/methods/execution.md` 的 `## 步骤` 执行。
- 只改卡声明范围；manifest-first；契约变更按 `AGENTS.d/agent/methods/change.md`。
- 跑 `project/tooling/check/check.ps1`（Linux：`project/tooling/check/check.sh`）；失败按 `AGENTS.d/agent/methods/diagnosis.md`。
- 勾执行项；不改需求范围，不自行把卡改成 `accepted`。

## 输出

- 命令、结果、diff、未覆盖项。

## 停止

- 见 `AGENTS.d/agent/methods/execution.md` 的停止条件；另：缺需求号、帽子不是 `dev`、卡被 `hold` 挂起。
