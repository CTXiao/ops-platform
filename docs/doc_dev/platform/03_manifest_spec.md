<!--
status: active
owner: lead
updated: 2026-12-15
source: docs/doc_dev/platform/v4_landing_plan.md
-->
# manifest 规范

## 位置

- 根：`project/manifest.json`。
- 节点：`project/<path>/manifest.json`。
- 能力卡片：`project/.../capabilities/<name>/manifest.json`，`parent` 指向所属域节点。
- `platform/backend`、`frontend-shell`、`db`、`validator` 是平台子节点，需 manifest；其内部 `cmd/internal/src/schema` 是载荷目录。
- 节点卡片下的 `backend/frontend/db/rules/commands` 也是载荷目录；由父 manifest 声明映射，不要求每个载荷子目录再放 manifest。

## 必填字段

| 字段 | 类型 | 说明 |
|---|---|---|
| `schema_version` | string | 固定 `1.0` |
| `id` | string | 与路径对应的点号 ID；根为 `root` |
| `path` | string | 相对 `project/` 的路径；根为空字符串 |
| `kind` | string | `root/branch/vendor/object/capability/support/runtime` |
| `title` | string | 手册标题 |
| `description` | string | 职责边界 |
| `owner` | string | `lead/dev/review/release/human` |
| `status` | string | `draft/active/frozen/archived` |
| `parent` | string/null | 逻辑父节点路径；根为 null |
| `allowed_child_kinds` | array | 允许的直属节点类型 |
| `capabilities` | array | 能力卡片；可为空 |

## 能力卡片字段

| 字段 | 必填 | 说明 |
|---|---|---|
| `id` | 是 | 全局唯一；建议 `<path>.<name>` |
| `title` | 是 | 能力名 |
| `mode` | 是 | `sync/async/schedule/event/workflow/interactive/stream` |
| `applicability` | 是 | 强/弱相关声明 |
| `progress` | 是 | `module/task/step` |
| `backend` | 否 | 相对节点目录的实现文件 |
| `commands` | 否 | 命令模板文件列表 |
| `rules` | 否 | 规则文件列表 |
| `ui` | 否 | 前端入口文件 |
| `requires_confirmation` | 否 | 操作类能力必须为 true |

## applicability

```json
{
  "strength": "strong",
  "vendor": ["abc"],
  "os_family": [],
  "os_distro": [],
  "version_range": [],
  "service_type": [],
  "cluster_type": [],
  "k8s_version_range": []
}
```

- `strength=weak`：通用能力，允许空维度。
- `strength=strong`：至少声明一个非空维度；无匹配时报“无适配卡片”。
