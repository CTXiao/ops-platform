<!--
status: active
owner: lead
scope: workspace/project
enforced_by: validator
updated: 2026-12-20
-->
# manifest 规范

## 位置

- 根 manifest 必须是 `project/00_manifest.json`。
- 命名空间、context、实体/feature 命名统一见 `naming.md` 与 `layout.md`；本文件只规定 manifest 字段、结构与校验。

## 必填字段

| 字段 | 类型 | 说明 |
|---|---|---|
| `schema_version` | string | 固定 `2.0` |
| `id` | string | 根为 `platform`；其余为 `platform.<path 点号>`，全局唯一 |
| `path` | string | 相对 `project/` 的路径；根为空字符串 |
| `kind` | string | `platform/component/module/workflow/extension/support/runtime` |
| `title` | string | 节点标题 |
| `description` | string | 一句边界描述；不得复述标题 |
| `owner` | string | `lead/dev/review/release/human` |
| `status` | string | `draft/active/frozen/archived` |
| `parent` | string/null | 父路径；可以是实体路径或已登记命名空间；根为 null |
| `entity` | object | `domain/type/tags`；概念只放这里 |
| `responsibilities` | array | 模块职责；active module 必填 |
| `allowed_child_kinds` | array | 允许的直属实体 kind |
| `dimensions` | object | 维度名 → `{path, entry}` |
| `features` | array | 可独立称呼的功能 |
| `checks` | array | 检查项文件/摘要 |

## 描述规则

- `description` 必须是单句文本：`做什么 + 对象/产出；不做什么 或 归谁`。
- 长度必须是 8–200 字符。
- 实体 description 必须含全角 `；`，其后写“不负责…”或归属。
- 禁止复述标题；禁止 `对象卡片`、`完整参考`、`TODO`、`待补充`。
- `description` 由 validator 强制校验；禁止引入结构化替代字段。

## 实体元数据

- `entity` 必须包含 `domain/type/tags`；概念只放这里，不建资源实例目录。
- 强/弱相关、厂商、版本等适配条件必须写 `applicability`。
- 资源实例与关联必须只按 `core/store/association.md` 的模型落地；禁止新增关系表、实例目录或模块私有存储。

## 维度与 feature

- 维度必须声明 `path` 与 `entry`；目录必须存在，`entry` 必须指向目录内文件。
- `features[].dimensions` 必须引用本节点已声明的维度名。
- feature 必须包含 `id`、`title`、`mode`、`progress`、`dimensions`；可选 `inputs`、`outputs`、`config`、`secrets`、`permissions`、`audit`、`requires_confirmation`、`workflow`。
- `secrets` 只允许 `vault://`、`env://`、`secret://`、`ref://`；操作类 `requires_confirmation` 必须为 true。

## 校验

- 结构必须通过 `project/tooling/validator/schema/node_manifest.schema.json`；未知字段直接失败。
- 语义必须通过 `project/tooling/validator/validate.py`；检查项见 `validation.md`。
- 新建实体必须使用 `project/tooling/scaffold/scaffold.py`，规则见 `tooling/scaffold/scaffold.md`。
