<!--
status: active
owner: lead
scope: workspace/project/core/internal/registry
enforced_by: review
updated: 2026-12-22
-->
# registry

- 前端只消费已启用模块、对象类型、关系、工作流；未启用不暴露。
- `DimensionRef`/`Feature` 为 legacy，不得用于新前端导航或维度模型。
- 工作流从编排包 `entries.workflow` 解析；解析失败启动失败。
- 只读视图按 id 排序，返回 items；不返回裸数组。
- 模块 `provides.functions` 载入 `Node.Functions` 与 `Registry.Functions`；workflow 步骤可用 function 或 legacy capability。
