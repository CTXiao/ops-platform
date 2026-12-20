---
name: ops-archive
description: 归档旧规则或旧文档；只改状态，不删除。
disable-model-invocation: true
user-invocable: true
---
# ops-archive

仅当前工作区。使用帽子 `lead`（`hat: lead`）。

## 输入

- `/ops-archive` 后的路径；缺失即停。目标必须在 `AGENTS.d/rules/` 或 `AGENTS.d/requirements/` 下。

## 执行

1. 校验工作区根、`AGENTS.md`、帽子 `lead`。
2. 扫描引用：列出引用该路径的文件与行；仍被 active 规则或卡引用即停。
3. 写 `status: archived` 与 `superseded_by`（如适用）；规则文件移入同 scope 的 `_archive/`，需求卡移入 `requirements/archive/`。
4. 不删除历史；同次清理引用并人工检查。
5. 输出旧路径、新路径、被替代关系。
