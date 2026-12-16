<!--
owner: lead
batch: B02
updated: 2026-12-16
source: human 2026-12-16：模板应复用、JSON 应走 schema、避免手写漂移
-->

# 模板生成与结构强校验

## 目标

骨架由模板渲染生成；结构由 JSON Schema 强制，未知字段直接失败。

## 范围

- 包含：`tooling/scaffold` 模板与命令、validator schema 校验。
- 不含：业务代码生成。

## 验收

- `scaffold.py` 可生成 module/dimension/workflow/doc/release。
- 未知字段被 validator 拒绝；有对应单测。

## 关联

- 文档：`spec/scaffold.md`、`spec/validation.md`、`tooling/scaffold`
- backlog：A002
