---
name: ops-refresh
description: 重生成需求清单；只写 index.md。
disable-model-invocation: true
user-invocable: true
---
# ops-refresh

无参数。仅当前工作区。使用帽子 `lead`（`hat: lead`）。

## 执行

1. 校验工作区根、`AGENTS.md`、帽子 `lead`。
2. 运行 `python project/platform/tooling/check/consistency.py --write`。
3. 只写 `AGENTS.d/project/platform/requirement/index.md`；不改卡、不改代码。
4. 报告重生成结果和差异摘要。
