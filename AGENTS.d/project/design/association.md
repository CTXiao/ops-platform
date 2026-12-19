<!--
status: active
owner: lead
updated: 2026-12-18
scope: association
requirements: 013
-->
# 关联模型：树节点 + 资源实例

## 1. 结论

平台只有一套关联模型：

- 概念与类型：manifest 的 `entity`（`domain/type/tags`）。
- 层级（树）：manifest 的 `path` 与 `parent`，由 validator 校验父子关系与命名空间。
- 资源实例：SQLite `asset` 行；`type_path` 指回实体 manifest 的 `path`，标准字段内联，扩展放 `labels_json`。
- 关联动作：`associate` 步骤把采集结果匹配到 `asset` 行并补标准字段；跨对象引用只靠 `asset.id`、`type_path` 与标准字段。

不引入第二套关系模型：没有关系表、没有图模型、没有实例目录、模块不建私有关联表。

## 2. 落点

| 层 | 载体 | 约束 |
|---|---|---|
| 树 | `00_manifest.json` 的 `path`/`parent` | 父必须是实体或已登记命名空间；`kind` 受 `allowed_child_kinds` 限制 |
| 实例 | `core/store/schema/001_init.sql` 的 `asset` | `type_path` 必须是已有 manifest 路径；标准字段不另建表 |
| 扩展 | `asset.labels_json` | 只放非标准标签；新增标准字段须改 schema 并说明为何不能复用 |
| 关联证据 | `artifact`、`task_step`、`audit_log` | associate 的输入、输出与规则文件路径写进步骤审计 |

`asset` 标准字段：`ip`、`cluster_id`、`namespace`、`pod_name`、`service_name`、`order_id`、`vendor`、`os`、`version`；类型由 `type_path` 表达，不重复存类型名。

## 3. 约束

- 禁止新增 `relation`/`edge`/`graph` 一类表；需要多对多时先用既有标准字段或 `labels_json` 表达，并先改本设计。
- 禁止为实例建目录或 manifest；实例不是实体，`entity` 不建实例目录。
- `module/*` 只声明 feature 与维度，不声明存储；同一模型不得在模块内复制。
- 任何关联查询必须能从 `type_path` 回到 manifest，不允许游离实例。

## 4. 现状证据

- `core/store/schema/001_init.sql` 只有 `asset`，无关系表。
- `tooling/validator` 校验 `parent`、`allowed_child_kinds` 与树一致性。
- `module/server/bmc` 的 `associate` feature 以 `asset` 为输出。

## 5. 变更入口

要改本模型：先改本文件（`active` 原地修订并更新 `updated`），再改 schema/spec，同次跑 `project/tooling/check/check.ps1`；不得先建表后补文档。
