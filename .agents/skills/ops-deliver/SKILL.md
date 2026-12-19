---
name: ops-deliver
description: 只读输出批次分组的波次、并行与串行原因；不写文件。
disable-model-invocation: true
user-invocable: true
---
# ops-deliver

仅当前工作区。分组规则见 `AGENTS.d/requirements/method.md` 的「分组」。

## 输入

- `/ops-deliver` 后的第一个 token 是批次号（`BNN`）；只支持 `--plan`；缺失即停。

## 执行

1. 校验工作区根和 `AGENTS.md`；不满足即停。
2. 运行 `python project/tooling/check/status.py --group <BNN>`（只读）。
3. 原样转述：组状态、波次（`[017,018] → [019] → …`）、每张卡的串行原因，以及 `hold` 挂起卡。
4. 只读；不写文件、不改卡、不启动执行；挂起卡不计入「下一张可执行」，恢复前先清 `hold`。

## 停止

- 批次号缺失、组不存在（命令返回非 0）、或要求 `--plan` 之外的写动作。
