<!--
status: active
owner: lead
scope: workspace
enforced_by: review
updated: 2026-12-20
-->
# 命名

- 目录名必须小写单 token；`AGENTS.d` 是唯一带点的业务目录，`.agents`、`.git` 为工具/版本控制目录。
- 文件名必须小写 topic，允许 `_` 连接多词；`_vNN` 为固定后缀。
- 禁止 `temp`、`tmp`、`new`、`old`、`final`、`latest` 等临时或模糊词。
- `/` 是唯一层级分隔符；名称内禁止 `-`、`_`、`.` 表达层级。
- 禁止用文件名编码状态、阶段、版本；版本只用于 tag 与发布说明。
- 禁止新建 README、索引文件或第二入口。
