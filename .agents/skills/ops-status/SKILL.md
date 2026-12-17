---
name: ops-status
description: 输出当前需求、决策、设计、manifest 状态；不落文件。
disable-model-invocation: true
user-invocable: true
---
# ops-status

无参数。仅当前工作区。

## 执行

1. 校验工作区根和 `AGENTS.md`。
2. 读需求清单、decision、design、manifest 状态。
3. 输出：需求状态计数、未完成执行项、pending 决策、active 设计、manifest/feature 数。
4. 只在对话输出，不写文件、不改任何内容。
