<!--
status: active
owner: lead
scope: workspace/project
enforced_by: validator
updated: 2026-12-20
-->
# project 结构

- `project/` 是唯一项目事实；根固定为 `core/`、`module/`、`flow/`、`tooling/`、`conf/`、`data/`、`bin/`、`00_manifest.json`、`Makefile`。
- 类型命名空间固定：`core/`、`module/`、`flow/`、`tooling/`；命名空间不是实体，不放 manifest 与实现。
- context 命名空间固定：`core/runtime|api|store|registry|ai|shell|config|plugin`；`module/server|network|os|service|cluster|cloud`；`flow/server|k8s|cloud`。
- 支撑/运行节点 `conf`、`data`、`bin` 由根 manifest 的 `allowed_child_kinds` 声明。
- 只有实体、工作流、扩展、支撑节点有 `00_manifest.json`；维度由父 manifest 的 `dimensions` 声明。
- 每个实体先有 manifest，再放 payload；`project/` 根与命名空间目录不散放文件。
- `rules/workspace/project/` 与 `project/` 目录 1:1：规则目录只用工程目录名，不建 `structure/`、`execution/`、`access/` 等分类层。
- `project` 根级规则直接放 `rules/workspace/project/*.md`；新增/删除 project 目录不需要维护子目录清单，路径由工程目录直接推导。
- payload 文件的规则用同名 `.md`（`commands/ipmi.yaml` → `commands/ipmi.md`）。
- 镜像目录即使暂无规则也必须存在，用 `.gitkeep` 占位；`.gitkeep` 不是规则。
- `consistency.py` 双向校验镜像：project 目录缺 scope 或 scope 无对应目录都失败。
- 新增 project 目录先登记本文件与 `../../agent/roles/write_scope.md`，再创建；登记与目录创建同一 commit，提交信息 `docs(registry): ...`。
