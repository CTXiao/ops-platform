---
name: ops-check
description: 跑全量门禁；只报告，不改代码。
disable-model-invocation: true
user-invocable: true
---
# ops-check

无参数。仅当前工作区。

## 执行

1. 校验工作区根和 `AGENTS.md`；不满足即停。
2. 运行 `project/platform/tooling/check/check.ps1`。
3. 只报告结果；不改代码、不改卡、不修失败。
4. 失败时列出命令、错误摘要和下一步建议；修复走 `/ops-build`。
