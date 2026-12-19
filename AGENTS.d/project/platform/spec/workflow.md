<!--
status: active
owner: lead
updated: 2026-12-17
source: AGENTS.d/project/archive/v4_landing_plan.md
-->
# workflow 规范

## 位置

- 顶层跨域编排：`project/platform/flow/<context>/<entity>/workflow.yaml`。
- 每个 `flow/<context>/<entity>` 目录必须有 `00_manifest.json`，`kind: workflow`，`workflow` 指向本目录 YAML。
- 不再使用独立 `workflows/` 容器；workflow 本身就是一个实体目录。

## 必填字段

| 字段 | 说明 |
|---|---|
| `schema_version` | 固定 `1.0` |
| `id` | 必须等于实体路径点号 ID，例如 `platform.flow.k8s.certreplace`；全局唯一 |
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
| `capability` | 是 | 引用 feature ID，如 `platform.module.cluster.k8s.cert.replace` |
| `mode` | 否 | 默认继承能力；可用于覆盖 |
| `depends_on` | 否 | 前置步骤 ID 数组 |
| `confirm` | 否 | 是否人工确认后执行 |
| `destructive` | 否 | 高危操作必须 `confirm: true` |
| `outputs` | 否 | 输出变量名数组 |

## 约束

- workflow `id` 必须与所属实体 manifest 的 `id` 完全一致；不一致视为非法。
- 步骤 ID 唯一；依赖必须存在；DAG 不允许环。
- 引用能力必须存在于 manifest 注册表。
- `destructive: true` 必须 `confirm: true`。
- 规则/过滤结果、每步输出、错误必须可审计。
- workflow 不实现采集/动作；只编排、传参、聚合、展示。
