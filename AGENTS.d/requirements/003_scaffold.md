<!--
status: done
owner: lead
batch: B02
labels: tooling
priority: p1
targets: project
updated: 2026-12-17
source: human 2026-12-16：模板应复用、JSON 应走 schema、避免手写漂移
decisions: D0003, D0010
-->

# 模板生成与结构强校验

## 目标

骨架由模板渲染生成；结构由 JSON Schema 强制，未知字段直接失败。

## 范围

- 包含：`tooling/scaffold` 模板与命令、validator schema 校验。
- 不含：业务代码生成。

## 验收

- `scaffold.py` 可生成 5 类骨架。
- 未知字段与空话描述被 validator 拒绝；有对应单测。

## 关联

- 文档：`AGENTS.d/project/platform/spec/scaffold.md`、`AGENTS.d/project/platform/spec/validation.md`、`tooling/scaffold`
