<!--
status: active
owner: lead
updated: 2026-12-16
confirmed_by: human
-->
# 文档流程

适用范围：`AGENTS.md` 以外的一切 `AGENTS.d/**/*.md`。

## 文件头

必须是第一段，字段一行一个，日期 `YYYY-MM-DD`：

<!--
status: draft
owner: dev
updated: 2026-12-16
-->

- 必填：`status`、`owner`、`updated`。
- 例外：需求卡 `project/platform/requirement/NNN_*.md` 用 `status` 表示需求生命周期（`proposed|accepted|doing|done|dropped`），并额外带 `batch`、`labels`、`priority`；`index.md` 为生成物，不手工编辑。
- `source`：派生来源。
- `superseded_by`：被替代文件，同时把本文件改 `archived`。
- `confirmed_by: human`：规范类变更经 human 确认后写。

## 状态

| 状态 | 含义 | 引用规则 |
|---|---|---|
| `draft` | 未完成或未自检 | 可跟踪协作；不进基线；不得作为 REF |
| `active` | 已通过自检 | 可跟踪、可引用 |
| `frozen` | 发布或基线冻结 | 只读；与 tag 或基线 commit 同次 |
| `archived` | 历史保留 | 只读；只作历史引用 |

- 新文档默认 `draft`。
- `draft → active`：完成 `AGENTS.md` §4.3 自检。
- `active → frozen`：仅 release 在发布时执行。
- `→ archived`：被替代或规则升级；写原因与替代关系。
- `frozen`/`archived` 不回 `active`；需要新 `_vNN` 或新 topic，写 `source`。

## 变更分级

| 级别 | 范围 | 处理 |
|---|---|---|
| 编辑性 | 错别字、格式、失效链接、无含义变化 | owner 直接改，更新 `updated` |
| 内容性 | 计划、方案、范围、验收、设计决策 | `draft` 直接改；`active` 先出草案，经 review + human 确认 |
| 规范性 | 路径、归属、状态、Git、目录结构、AGENTS 本身 | lead 起草；human 确认后改；写 `confirmed_by: human` |

## 归档与清理

- 规则废弃：`superseded_by` + `archived`，或移入 `AGENTS.d/archive/`。
- 规则升级：旧规则追加到 `AGENTS.d/project/platform/history/rule_history.md`。
- 同一任务内清理：旧路径引用、空目录、失效链接、临时文件。
- 改路径必须同次全局替换，并搜索验证无残留。

## 禁止

- 新建 README 或第二入口。
- 同一信息写在两个文件；重复内容只保留一处，其余引用。
- 删除历史规则文件；只能 `archived`。
