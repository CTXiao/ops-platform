<!--
status: accepted
owner: dev
batch: B04
labels: runtime, registry
priority: p1
targets: project
updated: 2026-12-19
hold: D0015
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

## 复核记录

2026-12-18 复核：未过期，仍是有效缺口。

- 依据仍在：`spec/manifest.md` 要求强/弱相关写 `applicability`；`validate.py` 校验 `strength=weak|strong` 与维度。
- 数据仍在：9 个 manifest 已声明 `applicability`（8 个 strong、1 个 weak），覆盖 BMC、MySQL、K8s、网络设备、块存储。
- 缺口仍在：`core/registry` 只有 loader，未解析 `applicability`，也没有 match 入口；强弱匹配与无适配报错尚未实现。
- 结论：不删除，也不按“过期”处理；是否现在做由排期决定，建议排在 011/022 之后。

## 执行项

- [ ] 规则匹配器与无适配报错 | owner=dev | 状态=open | 验收=错误码 + 强/弱相关单测
  - 分类：feature（`core/registry` 新增 `match`）。
  - 复用：manifest 的 `applicability`、`entity`；不新增 `rule_match` 表。
  - 反例：强相关无匹配必须报错；弱相关空维度必须通过。

## 关联

- 文档：`AGENTS.d/rules/workspace/project/manifest.md` applicability
