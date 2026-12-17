<!--
status: accepted
owner: dev
batch: B04
labels: runtime, registry
priority: p1
updated: 2026-12-16
source: human 2026-12-15：版本强弱相关必须规则化，无匹配要明确报错
-->

# 规则匹配器与无适配报错

## 目标

按 applicability 匹配 feature；无匹配返回明确错误码。

## 范围

- 包含：`core/registry` 匹配逻辑。
- 不含：规则执行与结果入库。

## 验收

- 强相关无匹配必须报错；弱相关空维度通过。
- 不新增 match 表；命中写任务 artifact。

## 执行项

- [ ] 规则匹配器与无适配报错 | owner=dev | 状态=open | 验收=错误码 + 强/弱相关单测
  - 分类：feature（`core/registry` 新增 `match`）。
  - 复用：manifest 的 `applicability`、`entity`；不新增 `rule_match` 表。
  - 反例：强相关无匹配必须报错；弱相关空维度必须通过。

## 关联

- 文档：`AGENTS.d/project/platform/spec/manifest.md` applicability
