<!--
status: active
owner: lead
scope: workspace/requirement
enforced_by: consistency
updated: 2026-12-20
-->
# 执行项

- 需求进入实施时，在卡内 `## 执行项` 增加一行：`- [ ] 标题 | owner=… | 状态=open|doing|blocked | 验收=…`。
- 一条需求可拆多条；同一执行项只归属一条需求。
- 没有需求就没有执行项；临时结构清理也要先登记需求。
- 完成后勾选 `[x]` 并把状态改 `done`；需求 `done` = 全部执行项勾选且验收通过。
- 状态 `blocked` 必填 `阻塞=`（依赖的需求号）；`解除=` 写解除条件或依赖需求号，可选。
- 字段之外的原因说明写缩进证据行，脚本只读字段。

```text
- [ ] 插件与内置统一模型 | owner=dev | 状态=blocked | 阻塞=009 | 解除=009 | 验收=同一 manifest 模型可加载插件
```

- 执行项可用 `target=… | hat=… | action=…` 收窄卡级集合；未写则继承卡头。
- 同卡执行项默认串行；需要并行时先拆卡，见 `parallel.md`。
