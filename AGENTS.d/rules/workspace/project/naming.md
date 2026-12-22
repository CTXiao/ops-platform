<!--
status: active
owner: lead
scope: workspace/project
enforced_by: review
updated: 2026-12-22
-->
# project 命名

| 对象 | 规则 |
|---|---|
| 模块 ID | 路径去掉 `children/` 后点分，每段 `[a-z][a-z0-9]*`，如 `net.huawei.ce6800` |
| 模块 type | 固定 `group`、`adapter`、`service`、`orchestration` |
| 能力 ID | `<契约命名空间>.<动作>`，如 `net.device.get_version` |
| 契约 ID | `<契约命名空间>@<major>.x` |
| 目录名 | 小写单 token，只表达实体或固定层名 |

- 模块 ID 必须等于目录路径去掉 `children/` 段的点分形式，两者不一致即非法。
- 契约 ID 全局唯一；契约 owner 必须是 group 或 service，同一能力最多一个非 adapter owner；adapter 的 `provides` 允许与契约同名作为实现，实现单独登记；同一模块内能力 ID 不得重复。
- 编排包也用 `module.json`，`type` 为 `orchestration`；workflow 不是包类型。
- 统一用 V5 词：package、module、capability、orchestration、workflow、children。
- 禁止 plugin、scenario、feature、dimension、submodule、contracts 作为技术实体或目录名；`depends_on.contracts` 是字段名，不受此限。
- 旧 `platform.*` ID 只在迁移窗口内有效；新 ID 不带 `platform.` 前缀。
- 模块名必须是被管对象或契约域，不用动作；动作写入能力 ID。
- 禁止用 `-`、`_`、`.` 表达层级；点只用于 ID。
