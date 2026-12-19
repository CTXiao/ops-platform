<!--
status: active
owner: lead
updated: 2026-12-17
confirmed_by: human
-->
# 命名规范

## 平台代码

| 对象 | 规则 | 示例 |
|---|---|---|
| 命名空间 | 固定集合 | `core`、`module`、`flow`、`extension`、`tooling` |
| context | 固定集合 | `server`、`cluster`、`runtime`、`api` |
| 实体名 | `[a-z][a-z0-9]*` | `bmc`、`blockstorage`、`postgres` |
| feature 名 | `[a-z][a-z0-9]*` | `inventory`、`acceptancecheck` |
| 维度名 | 固定集合 | `backend`、`frontend`、`db`、`commands`、`queries`、`rules`、`checks` |

- `/` 是唯一层级分隔符。
- 实体名、context 名、feature 名禁止 `-`、`_`、`.`；多词压成单 token。
- 类型由命名空间表达，不再使用 `core-`、`mod-`、`flow-`、`ext-` 前缀。
- 全局 ID = 路径点号形式：`platform.module.server.bmc`。
- feature ID = `<entity-id>.<feature>`：`platform.module.server.bmc.inventory`。
- workflow YAML 的 `id` 必须等于所属实体 manifest 的 `id`。

## 命名语义

- 模块名 = 被管理对象，不用动作：`bmc` 而不是 `collectbmc`。
- 动作与结果写在 feature：`inventory`、`check`、`inspect`、`replace`。
- 一个模块同时含采集/检查/操作时，靠 feature 区分，不拆模块。

## 团队文档

- 目录名：业务目录小写单 token；`AGENTS.d` 是唯一带点的业务目录，`.agents`、`.git` 为工具/版本控制目录。
- 文件名：小写 topic；允许 `_` 连接多词；`release_<topic>.md`、`_vNN` 为固定后缀。
- 需求卡：`requirements/<NNN>_<topic>.md`；编号是身份，不是分类。
- 编号前缀只作身份，不承担分类；分类用卡头 `labels` 与 `targets` 表达。
- 禁止 `temp`、`tmp`、`new`、`old`、`final`、`latest` 等临时或模糊词。

## 反例

```text
mod-server-bmc        # 用了旧前缀和层级分隔符
mod_cloud_block_storage   # 名称内混用 _ 表达层级
module/server/collect-bmc # 动作进模块名，且含 -
docs/platform/README.md   # 第二入口
```
