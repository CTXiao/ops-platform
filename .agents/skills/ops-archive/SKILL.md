---
name: ops-archive
description: 归档旧文档或旧设计；只改状态，不删除。
disable-model-invocation: true
user-invocable: true
---
# ops-archive

仅当前工作区。使用帽子 `lead`（`hat: lead`）。

## 输入

- `/ops-archive` 后的路径；缺失即停。路径不在 agent/project/workspace 下时，显式给 `--target`。

## 执行

1. 校验工作区根、`AGENTS.md`、帽子 `lead`。
2. 跑 `python project/tooling/check/preflight.py archive <路径> --dry-run [--target agent|project|workspace]`（目标在 `AGENTS.d/` 下、列出引用命中与改写预览）；非 0 即停。
3. 写 `status: archived` 与 `superseded_by`（如适用），移入对应维度的 `archive/`。
4. 不删除历史；同次清理引用并跑 `project/tooling/check/check.ps1`（Linux：`project/tooling/check/check.sh`）。
5. 输出旧路径、新路径、被替代关系。
