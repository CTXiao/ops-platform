<!--
status: active
owner: lead
scope: workspace/project
enforced_by: validator
updated: 2026-12-20
-->
# project 命名

| 对象 | 规则 |
|---|---|
| 命名空间 | 固定集合 `core`、`module`、`flow`、`tooling` |
| context | 固定集合 `server`、`cluster`、`runtime`、`api` 等，见 `layout.md` |
| 实体名 | `[a-z][a-z0-9]*` |
| feature 名 | `[a-z][a-z0-9]*` |
| 维度名 | 固定集合 `backend`、`frontend`、`db`、`commands`、`queries`、`rules`、`checks` |

- `/` 是唯一层级分隔符；实体名、context 名、feature 名禁止 `-`、`_`、`.`。
- 类型由命名空间表达，不使用 `core-`、`mod-`、`flow-`、`ext-` 前缀。
- 全局 ID 必须是路径点号形式：`platform.module.server.bmc`。
- feature ID 必须是 `<entity-id>.<feature>`：`platform.module.server.bmc.inventory`。
- workflow YAML 的 `id` 必须等于所属实体 manifest 的 `id`。
- 模块名必须是被管理对象，不用动作：`bmc` 而不是 `collectbmc`；动作与结果写在 feature。
