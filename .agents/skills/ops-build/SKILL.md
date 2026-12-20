---
name: ops-build
description: 从 accepted/doing 需求卡执行任务；不接受自由文本需求。
disable-model-invocation: true
user-invocable: true
---
# ops-build

仅当前工作区。使用帽子 `dev`（`hat: dev`）。共享契约：`AGENTS.d/rules/workspace/agent/execution.md`。

## 输入

- `/ops-build` 后的第一个 token 是需求号；缺失即停。
- 不接受自由文本需求；需求正文必须在卡里。

## 启动

1. 校验工作区根、`AGENTS.md`、卡路径。
2. 跑 `python project/tooling/check/status.py --preflight <NNN> --hat dev`；非 0 即停并按输出原因处理（卡状态、挂起、未完成项、帽子）。
3. 建议独立会话；当前会话有探索历史则先开新会话。

## 执行

- 步骤、范围、门禁、勾选、交付一律按 `AGENTS.d/rules/workspace/agent/execution.md`；本命令不另立要求。

## 停止

- 见 `AGENTS.d/rules/workspace/agent/execution.md` 的停止条件；另：缺需求号、帽子不在卡 `hats` 内、卡被 `hold` 挂起。
