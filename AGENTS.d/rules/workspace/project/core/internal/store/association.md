<!--
status: active
owner: lead
scope: workspace/project/core/internal/store
enforced_by: review
updated: 2026-12-23
-->
# 对象与关系注册表

- 对象类型与关系类型都由注册表声明，不写死在代码；类型清单与边清单可演进，但每次变更都要版本化并评审。
- 类型注册表登记：类型名、所属家族、拥有模块、可采集字段来源；组织与位置是独立资产，不做字符串属性。
- 关系注册表登记：`source_type`、`target_type`、语义、家族、基数、归属约束、发现顺序；缺一不登记。
- 基数与归属约束必须写入校验：声明“仅属一个”的边，出现第二个 owner 即拒绝。
- 对象身份由所属能力声明；asset 以 (object_type, identity_key) 唯一，关系两端只能是已入库对象。
- 对象类型与关系由 manifest 的 `provides.object_types` 与 `relations` 唯一声明；构建期校验全局唯一、两端已声明、三元组不重复。
- 发现顺序写在 `relations[].discovery`：场景内序号从 1 连续，不跳号；执行器按声明顺序推进，不得在代码里另排。
- 关联写入前必须按注册表校验 (source_type,target_type,semantics)；未登记的三元组直接拒绝，错误需带三元组。
- 声明了 discovery 的关联，写入时把 scenario 与 order 并入 evidence；已有同名证据不覆盖。
- 对象与关联的每次写入必须产生时间线事件：对象记 created/updated，关联记 added/updated，事件落 log_entry。
- 时间线事件只追加，字段含 object_type、object_id、change、before/after 摘要与 execution 锚点。
- 人工写入走 `POST /associations`，execution_id 固定 `api-manual` 以标识来源；校验与能力写入共用同一 ValidatedStore。
- 禁止冗余边：两端已存在 ≤2 跳路径时拒绝登记；禁止跨家族抄近路，只能经登记锚点相连。
- 关系只有一种形态：有向边 `source → target`；语义由类型对与注册表决定，禁止自由 `kind` 字符串。
- 表结构只允许 `asset` 与 `association` 两张对象相关表；禁止新增关系表、实例表或图存储。
- 关联证据必须写 `artifact`、`execution_node`、`audit_log`；`association` 必须带 `execution_id` 或 `audit_id`。
- 对象类型变更先改注册表与规则，再改 schema 与实现；旧数据按注册表版本兼容读取。
