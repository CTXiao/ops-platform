# ops-build

仅当前工作区。共享契约：`AGENTS.d/agent/methods/execution.md`；需求规则：`AGENTS.d/requirements/method.md`。

本 skill 只定义命令入口与额外约束，不复制 `AGENTS.d/agent/methods/execution.md` 的步骤。

## 输入

- 用户消息中 `/ops-build` 后的第一个 token 是需求号；缺失即停。
- 不接受自由文本需求；需求正文必须在卡里。

## 启动

- 跑 `python project/tooling/check/status.py --preflight <NNN> --hat dev`；非 0 即停并按输出原因处理（卡状态、挂起、未完成项、帽子）。
- 建议独立会话；当前会话有探索历史则先开新会话。

## 执行

- 启动检查、步骤、范围、门禁、勾选、交付一律按 `AGENTS.d/agent/methods/execution.md`；本命令不另立要求。

## 停止

- 见 `AGENTS.d/agent/methods/execution.md` 的停止条件；另：缺需求号、帽子不是 `dev`、卡被 `hold` 挂起。