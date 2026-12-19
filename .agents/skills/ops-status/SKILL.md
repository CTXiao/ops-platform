---
name: ops-status
description: 输出当前需求、决策、设计、manifest 状态；不落文件。
disable-model-invocation: true
user-invocable: true
---
# ops-status

无参数。仅当前工作区。

## 执行

1. 校验工作区根和 `AGENTS.md`；不满足即停。
2. 运行 `python project/tooling/check/status.py`（只读，5 段输出）。
3. 原样转述：首行分支与脏文件数，以及 5 段（需求状态计数、未完成执行项、pending 决策、active 设计、manifest/feature/workflow 计数）。
4. 只在对话输出；不写文件、不改卡、不改代码。

## 命令附加

| 参数 | 用途 |
|---|---|
| `--json` | 稳定字段与排序，供脚本复用 |
| `--next <NNN>` | 该需求下一个未完成执行项 |
| `--preflight <NNN>` | `/ops-build` 前置判定（卡状态、挂起、未完成项、帽子） |
| `--hat <hat>` | 配合 `--preflight` 校验当前帽子；`--role` 兼容旧调用 |
| `--group <BNN>` | 批次分组的波次、串行原因与挂起卡（只读） |

- 批次计划用 `--group <BNN>`（原 `/ops-deliver --plan` 已并入本命令）。
- 计数与 `consistency.py`、`validate.py` 同源；不一致按缺陷处理。
- `--preflight` 不通过时退出码非 0，按输出原因停下。
