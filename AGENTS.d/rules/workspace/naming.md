<!--
status: active
owner: lead
scope: workspace
enforced_by: review
updated: 2026-12-20
-->
# 命名

## 通用

- 目录名：小写单 token；`AGENTS.d` 是唯一带点的业务目录，`.agents`、`.git` 为工具/版本控制目录。
- 文件名：小写 topic，允许 `_` 连接多词；`release_<topic>.md`、`_vNN` 为固定后缀。
- 禁止 `temp`、`tmp`、`new`、`old`、`final`、`latest` 等临时或模糊词。
- `/` 是唯一层级分隔符；名称内禁止 `-`、`_`、`.` 表达层级。

## 需求与规则

- 需求卡：`requirements/<NNN>_<topic>.md`；编号是身份，不是分类；分类用卡头 `labels`/`targets`。
- 规则文件：scope 目录内用小写 topic `.md`；文件名表达 subject，不表达 kind。
- 归档文件保留原名；不因归档改名，不复用已归档文件名。
- 决策 ID 四位补零 `D0001`；需求号三位补零；只递增、不复用。

## 禁止

- 第二入口、索引文件、README。
- 用文件名编码状态、阶段、版本；版本只用于 tag 与发布说明。
