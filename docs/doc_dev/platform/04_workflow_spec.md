<!--
status: active
owner: lead
updated: 2026-12-15
source: docs/doc_dev/platform/v4_landing_plan.md
-->
# workflow 规范

## 位置

- 顶层跨域编排：`workflows/*.yaml`。
- 域内局部编排：`project/<path>/workflows/*.yaml`。
- `workflows/manifest.json` 登记顶层 workflow 文件。

## 必填字段

| 字段 | 说明 |
|---|---|
| `schema_version` | 固定 `1.0` |
| `id` | 全局唯一 |
| `title` | 名称 |
| `owner` | `lead/dev/review/release/human` |
| `status` | `draft/active/frozen/archived` |
| `inputs` | 输入参数数组 |
| `steps` | DAG 步骤数组 |
| `outputs` | 输出页面/结果结构 |

## 步骤字段

| 字段 | 必填 | 说明 |
|---|---|---|
| `id` | 是 | workflow 内唯一 |
| `title` | 是 | 步骤名 |
| `capability` | 是 | 引用 tree 中能力 ID |
| `mode` | 否 | 默认继承能力；可用于覆盖 |
| `depends_on` | 否 | 前置步骤 ID 数组 |
| `confirm` | 否 | 是否人工确认后执行 |
| `destructive` | 否 | 高危操作必须 `confirm: true` |
| `outputs` | 否 | 输出变量名数组 |

## 约束

- 步骤 ID 唯一；依赖必须存在；DAG 不允许环。
- 引用能力必须存在于 manifest 注册表。
- `destructive: true` 必须 `confirm: true`。
- 规则/过滤结果、每步输出、错误必须可审计。
- workflow 不实现采集/动作；只编排、传参、聚合、展示。
