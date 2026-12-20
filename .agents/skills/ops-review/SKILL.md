---
name: ops-review
description: 只读评审需求卡和 diff；输出报告。
disable-model-invocation: true
user-invocable: true
---
# ops-review

仅当前工作区。使用帽子 `review`（`hat: review`）。共享契约见 `AGENTS.d/rules/workspace/agent/execution.md`。

## 输入

- `/ops-review` 后的需求号或 commit；缺失即停。只给 commit 时，评审范围为该 commit 的改动。

## 执行

1. 校验工作区根、`AGENTS.md`、帽子 `review`。
2. 跑 `python project/tooling/check/preflight.py review` 取「文件 → 归属」清单；再读卡、binding 规则、diff、验证证据。
3. 按 `AGENTS.d/rules/workspace/agent/roles/review/duties.md` 的检查清单，以及 `AGENTS.d/rules/workspace/project/validation.md` 的门禁项，检查路径、契约、文档、测试、Git 范围。
4. 只写 `outputs/output_agent/review/<topic>_review.md`；不改代码、不改卡。
5. 输出 `blocker|major|minor`，附路径、原因、修复建议。

## 停止

- 缺需求号/commit、帽子不是 `review`、工作区根与 `AGENTS.md` 不符。
- 需要写代码、改卡或执行 Git 写操作时：停，交回对应帽。
