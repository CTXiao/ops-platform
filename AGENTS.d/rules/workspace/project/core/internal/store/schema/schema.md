<!--
status: active
owner: lead
scope: workspace/project/core/internal/store/schema
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# schema

- 对象相关表只有 object_type、asset、association 三张；禁止新增实例表、关系表或图存储。
- asset 身份以 `(project_id, object_type, identity_key)` 唯一；identity_key 为 NULL 时不参与唯一约束。项目是对象身份作用域，不同项目的同名 IP/主机名不得互相覆盖；存量空 project_id 行保留但不参与新项目唯一键。
- identity_key 统一去空格并转小写后写入；空身份不得入库，不得用随机 ID 代替。
- 每次采集刷新 asset.last_execution_id 与 last_seen_at；created_at 在更新时保持不变。
- 新增列必须同次进入 001_init.sql 与 Migrate 的列回填清单；已执行迁移不改写。
- `asset.project_id` 与 `execution_node.project_id` 是项目归属列；项目对象自身即项目 ID，配置/资源/基线继承所属项目，执行根节点记录其业务项目。
- `landing_evidence` 存项目观测证据（信号 JSON、事实 JSON、来源、观测时间）；`landing_candidate` 按 `(project_id,address)` 唯一，存状态、匹配数组、证据统计、确认时间与对象类型。两者是接维过程的领域数据，不新增第二套对象实例或关系表。
- `access_credential`、`access_range` 是项目接入配置领域表，不是对象实例或关系表：凭据表只存 AEAD 密文、公开字段、显式绑定范围与后端来源；范围表只存规范化 IPv4/CIDR。
- `onboarding_plan` 只保存一次接入运行的不可变计划快照，用于失败项重跑与已完成项跳过；不得替代 Execution 或第二套进度模型。
- `access_credential` 扩展公开验证元数据列：`auth_protocol`、`transport_protocol`、`permission_level`、`applicability_json`、`readonly_status`、`last_verified_at`、`failure_category`、`verification_source_json`、`limitations_json`。只存枚举、时间、公开受限能力代码、适用范围和来源引用，不存原始错误、认证头或额外秘密副本。
- 新列必须同次进入 `001_init.sql` 与 `Migrate` 列回填清单；历史数据库仅以 `ALTER TABLE ADD COLUMN` 回填，旧行默认 `permission_level=unknown`、`readonly_status=unverified`、空失败分类/验证来源，保留原 `ciphertext`、公开字段、范围绑定与来源不变，解密路径无需迁移密文。
- SQLite 与内存仓储对新增字段的读取、写入、克隆、项目隔离行为一致；新增字段只通过现有 `access_credential` 表持久化，不新增第二套凭据或验证历史表；更新验证结果不改变密文、材料版本、名称或绑定范围。
