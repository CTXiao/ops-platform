<!--
status: active
owner: lead
updated: 2026-12-16
source: AGENTS.d/archive/v4_landing_plan.md
-->
# manifest 规范

## 位置与命名空间

- 根：`project/platform/00_manifest.json`。
- 类型命名空间：`core/`、`module/`、`flow/`、`extension/`、`tooling/`。
- context 命名空间：`core/runtime|api|store|registry|ai|shell|config|plugin`；`module/server|network|os|service|cluster|cloud`；`flow/server|k8s|cloud`。
- 命名空间不是实体，不放 manifest、不放实现；只有叶子实体和维度目录有 `00_manifest.json`。
- 示例叶子：`core/runtime`、`module/server/bmc`、`module/cluster/k8s/pod`、`flow/k8s/certreplace`。

## 命名规则

- `/` 是唯一层级分隔符。
- 实体名、context 名、feature 名只允许 `[a-z][a-z0-9]*`。
- 名称内禁止 `-`、`_`、`.`；多词用单一 token，例如 `blockstorage`。
- 类型由命名空间表达，不再使用 `core-`、`mod-`、`flow-`、`ext-` 前缀。
- 全局 ID = 路径点号形式：`platform.module.server.bmc`。
- feature ID = `<entity-id>.<feature>`：`platform.module.server.bmc.inventory`。

## 必填字段

| 字段 | 类型 | 说明 |
|---|---|---|
| `schema_version` | string | 固定 `2.0` |
| `id` | string | 根为 `platform`；其余为 `platform.<path 点号>`，全局唯一 |
| `path` | string | 相对 `project/platform/` 的路径；根为空字符串 |
| `kind` | string | `platform/component/module/dimension/workflow/extension/support/runtime` |
| `title` | string | 实体/维度标题 |
| `description` | string | 一句边界描述；不得复述标题 |
| `owner` | string | `lead/dev/review/release/human` |
| `status` | string | `draft/active/frozen/archived` |
| `parent` | string/null | 父路径；可以是实体路径或已登记命名空间；根为 null |
| `entity` | object | `domain/type/tags`；概念只放这里 |
| `responsibilities` | array | 模块职责；active module 必填 |
| `allowed_child_kinds` | array | 允许的直属实体 kind；命名空间由校验器登记 |
| `dimensions` | object | 维度名 → `{path, manifest}` |
| `features` | array | 可独立称呼的功能 |
| `checks` | array | 检查项文件/摘要 |

## 描述规则

`description` 是单句文本，成分固定为：

```text
做什么 + 对象/产出；不做什么 或 归谁
```

| 项 | 要求 |
|---|---|
| 长度 | 8–200 字符 |
| 边界 | 实体（platform/component/module）必须含全角 `；`，其后写“不负责…”或归属 |
| 维度 | 可省略边界，但必须写清对象或产出，不能只写“查询/卡片” |
| 禁止 | 复述标题；`对象卡片`、`完整参考`、`TODO`、`待补充` |

合格：

```text
采集服务器 BMC 资产与健康信息，并与主机/OS 记录关联；不负责 OS 内部采集。
订单增量表；记录 order_id、状态与工作流实例，不含历史归档。
```

不合格：`BMC 对象卡片`、`完整参考模块`、`订单查询`、`Pod 状态子模块`。

由 validator 强制执行；不引入结构化字段，避免为一句描述增加层层字段。

## 实体元数据

```json
{
  "domain": "infra",
  "type": "bmc",
  "tags": ["server", "hardware"]
}
```

- `domain/type/tags` 表达概念；概念不建资源实例目录。
- 强/弱相关、厂商、版本等适配条件写 `applicability`。

## 维度

```json
"dimensions": {
  "backend": { "path": "backend", "manifest": "backend/00_manifest.json" },
  "frontend": { "path": "frontend", "manifest": "frontend/00_manifest.json" },
  "db": { "path": "db", "manifest": "db/00_manifest.json" },
  "commands": { "path": "commands", "manifest": "commands/00_manifest.json" },
  "queries": { "path": "queries", "manifest": "queries/00_manifest.json" },
  "rules": { "path": "rules", "manifest": "rules/00_manifest.json" },
  "checks": { "path": "checks", "manifest": "checks/00_manifest.json" }
}
```

- 维度 manifest 的 `parent` 必须指向所属实体。
- `features[].dimensions` 引用本节点已声明的维度名。
- 维度 manifest 用 `entry` 表达主入口，用 `files` 数组表达全部载荷文件；多值字段禁止用逗号分隔字符串。

## feature

| 字段 | 必填 | 说明 |
|---|---|---|
| `id` | 是 | `<entity-id>.<feature>`；全局唯一 |
| `title` | 是 | 功能名 |
| `mode` | 是 | `sync/async/schedule/event/workflow/interactive/stream` |
| `progress` | 是 | `module/task/step` |
| `dimensions` | 是 | 使用的维度名数组 |
| `inputs` | 否 | 输入参数/schema 名 |
| `outputs` | 否 | 输出结果/schema 名 |
| `config` | 否 | 非敏感配置键 |
| `secrets` | 否 | 凭据引用，只允许 `vault://`、`env://`、`secret://`、`ref://` |
| `permissions` | 否 | 所需权限 |
| `audit` | 否 | 审计字段 |
| `requires_confirmation` | 否 | 操作类必须为 true |
| `workflow` | 否 | 关联 workflow 路径 |

同一 feature 的 frontend/backend/db/commands/queries/rules/checks 通过同一个 feature ID 和维度映射关联。

## 校验

- 结构：JSON Schema `tooling/validator/schema/node_manifest.schema.json`，未知字段直接失败。
- 语义：`tooling/validator/validate.py`，检查项见 `spec/validation.md`。
- 新建实体用 `tooling/scaffold` 生成骨架，见 `spec/scaffold.md`。
