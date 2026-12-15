<!--
status: active
owner: lead
updated: 2026-12-16
source: docs/platform/v4_landing_plan.md
-->
# manifest 规范

## 位置

- 根：`project/platform/00_manifest.json`。
- 实体/维度：`project/platform/<path>/00_manifest.json`。
- 每个实体、每个维度目录都必须有 `00_manifest.json`。
- `core-backend`、`core-frontend`、`core-db`、`core-commands`、`core-queries`、`core-validator` 是平台组件节点。
- 组件/维度内部的 `cmd/internal/src/schema` 等代码目录不再单独要求 manifest，由所属 manifest 的 `entry/files` 声明。

## 必填字段

| 字段 | 类型 | 说明 |
|---|---|---|
| `schema_version` | string | 固定 `2.0` |
| `id` | string | 根为 `platform`；其余为 `platform.<path 点号>`，全局唯一 |
| `path` | string | 相对 `project/platform/` 的路径；根为空字符串 |
| `kind` | string | `platform/component/module/dimension/workflow/extension/support/runtime` |
| `title` | string | 实体/维度标题 |
| `description` | string | 职责边界 |
| `owner` | string | `lead/dev/review/release/human` |
| `status` | string | `draft/active/frozen/archived` |
| `parent` | string/null | 父节点路径；根为 null |
| `entity` | object | `domain/type/tags`；概念只放这里 |
| `responsibilities` | array | 模块职责；active module 必填 |
| `allowed_child_kinds` | array | 允许的直属节点 kind |
| `dimensions` | object | 维度名 → `{path, manifest}` |
| `features` | array | 可独立称呼的功能，见下 |
| `checks` | array | 检查项文件/摘要 |

## module 命名与准入

- `mod_<context>_<subject>`；`context` 取 `server/network/os/service/cluster/cloud`。
- 按第一个 `_` 切分 context/subject；`mod` 路径和 feature ID 禁止 `-`。
- `subject` 是对象/厂商/技术，不是动作；动作放 `features[].mode/title`。
- 一级不按 `infra/os/cloud` 建目录；context 只做名称和 `entity.domain`。
- 无共享代码不建父模块；父模块必须有共享代码/规则或真实子模块。
- 无真实 feature/子模块的模块不建目录；登记到 `07_v4_compliance.md` 待办。

示例：

```text
mod_server_bmc
mod_network_abc
mod_service_mysql
mod_cluster_k8s
mod_cloud_block_storage
mod_os_linux（有真实 feature 后再建）
```

## 实体元数据

```json
{
  "domain": "infra",
  "type": "bmc",
  "tags": ["server", "hardware"]
}
```

- `domain/type/tags` 表达概念，不建 `infra/server` 目录。
- 强/弱相关、厂商、版本等适配条件写 `applicability`（可选但推荐）。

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
| `id` | 是 | `<node-id>.<feature>`；全局唯一 |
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
| `workflow` | 否 | 关联 workflow 路径（相对本节点） |

同一 feature 的 frontend/backend/db/commands/queries/rules/checks 通过同一个 feature ID 和 manifest 维度映射关联，不靠文件名猜测。

## 校验规则

- `id`/`path`/`parent` 必须一致；父节点必须存在且允许该 kind。
- 实体/维度目录缺 `00_manifest.json` 直接失败。
- feature ID 全局唯一；维度引用必须存在。
- workflow 能力引用必须能解析到 feature；DAG 不允许环。
- destructive workflow 步骤必须 `confirm: true`。
