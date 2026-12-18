<!--
status: accepted
owner: dev
batch: B04
labels: runtime, registry
priority: p1
updated: 2026-12-18
source: human 2026-12-15：版本强弱相关必须规则化，无匹配要明确报错
decisions: D0015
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

## 复核与暂缓

2026-12-18 复核：未过期，但当前空转。

- 依据仍在：`spec/manifest.md` 要求强/弱相关写 `applicability`；`validate.py` 已校验 `strength=weak|strong` 与维度。
- 但 `project/platform/**` 目前没有任何 manifest 声明 `applicability`；`core/registry` 只有 loader，没有 match。
- 结论：不删除；暂缓，等首个多厂商/版本适配场景出现再启动，启动时先补一个带 `applicability` 的 manifest 样本。

## 执行项

- [ ] 规则匹配器与无适配报错 | owner=dev | 状态=open | 验收=错误码 + 强/弱相关单测
  - 分类：feature（`core/registry` 新增 `match`）。
  - 复用：manifest 的 `applicability`、`entity`；不新增 `rule_match` 表。
  - 反例：强相关无匹配必须报错；弱相关空维度必须通过。

## 关联

- 文档：`AGENTS.d/project/platform/spec/manifest.md` applicability
