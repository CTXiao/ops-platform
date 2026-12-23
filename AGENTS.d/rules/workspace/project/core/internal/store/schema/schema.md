<!--
status: active
owner: lead
scope: workspace/project/core/internal/store/schema
enforced_by: review
updated: 2026-12-23
-->
# schema

- 对象相关表只有 object_type、asset、association 三张；禁止新增实例表、关系表或图存储。
- asset 身份以 (object_type, identity_key) 唯一；identity_key 为 NULL 时不参与唯一约束。
- identity_key 统一去空格并转小写后写入；空身份不得入库，不得用随机 ID 代替。
- 每次采集刷新 asset.last_execution_id 与 last_seen_at；created_at 在更新时保持不变。
- 新增列必须同次进入 001_init.sql 与 Migrate 的列回填清单；已执行迁移不改写。
