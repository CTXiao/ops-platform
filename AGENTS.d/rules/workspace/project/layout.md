<!--
status: active
owner: lead
scope: workspace/project
enforced_by: validator
updated: 2026-12-20
-->
# project 结构

- `project/` 根固定为 `core/`、`module/`、`flow/`、`tooling/`、`conf/`、`data/`、`bin/`、`00_manifest.json`、`Makefile`。
- 类型命名空间：`core/`、`module/`、`flow/`、`tooling/`；命名空间不是实体，不放 manifest 与实现。
- context 命名空间：`core/runtime|api|store|registry|ai|shell|config|plugin`；`module/server|network|os|service|cluster|cloud`；`flow/server|k8s|cloud`。
- 支撑/运行节点：`conf`（support）、`data`、`bin`（runtime），挂在根下，由根 manifest 的 `allowed_child_kinds` 声明。
- 只有实体、工作流、扩展、支撑节点有 `00_manifest.json`；维度由父 manifest 的 `dimensions` 声明。
- 示例叶子：`core/runtime`、`module/server/bmc`、`module/cluster/k8s/pod`、`flow/k8s/certreplace`。
- 每个实体先有 manifest，再放 payload；根与命名空间不散放文件。
- 新增目录先登记 `../layout.md` 与 `../agent/roles/write_scope.md`，再创建。
