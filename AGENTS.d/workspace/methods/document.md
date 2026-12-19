<!--
status: active
owner: lead
updated: 2026-12-17
confirmed_by: human
-->
# 文档流程

适用范围：`AGENTS.d/**/*.md`；`AGENTS.md` 的写作规则同样以本文件为准。

## 文件头

必须是第一段，字段一行一个，日期 `YYYY-MM-DD`：

<!--
status: draft
owner: dev
updated: 2026-12-16
-->

- 必填：`status`、`owner`、`updated`。
- 例外：需求卡 `requirements/NNN_*.md` 用 `status` 表示需求生命周期（`proposed|accepted|doing|done|dropped`），并额外带 `batch`、`labels`、`priority`；`index.md` 为生成物，不手工编辑。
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
- `draft → active`：完成本文件 `## 状态` 与 `## 写作规则` 自检，并跑 `project/tooling/check/check.ps1`（Linux 用 `project/tooling/check/check.sh`）。
- `active → frozen`：仅 release 在发布时执行。
- `→ archived`：被替代或规则升级；写原因与替代关系。
- `frozen`/`archived` 不回 `active`；需要新 `_vNN` 或新 topic，写 `source`。
- 设计文档额外使用 `superseded`（被新设计取代，写 `superseded_by`），见 `AGENTS.d/agent/methods/design.md`。

## 对象生命周期

| 对象 | 创建 | 更新 | 归档/终止 | 删除 |
|---|---|---|---|---|
| 需求卡 | human 意图，`proposed` | `accepted`、`doing`、执行项 | `done`/`dropped` 后只读 | 不删除；Git 保留 |
| 决策 | 真实取舍，`pending` | `landed`、`superseded`、`withdrawn` | `superseded`/`withdrawn` 后只读 | 不删除行 |
| 设计 | 跨需求真相，`draft` | `active` 原地修订 | 被新设计取代，`superseded` + `superseded_by` | 不删除；Git 保留 |
| manifest | 新实体/工作流/扩展/支撑节点声明，`draft` | `active`；与 payload 同次改 | `frozen`/`archived` | 引用清零后才删目录；ID 不复用 |
| 生成清单 | `python project/tooling/check/consistency.py --write` | 重生成 | 随源变化 | 不手工编辑 |
| 规则历史 | 一次性迁移 | 冻结 | `archive/` | 不再作为 active 文件 |
| L3 证据 | 聊天/会议原始记录 | 按需追加 | 需求关闭后按审计价值归档或删除 | 不作为规则来源；不默认读 |

## 变更分级

| 级别 | 范围 | 处理 |
|---|---|---|
| 编辑性 | 错别字、格式、失效链接、无含义变化 | owner 直接改，更新 `updated` |
| 内容性 | 计划、方案、范围、验收、设计决策 | `draft` 直接改；`active` 先出草案，经 review + human 确认 |
| 规范性 | 路径、归属、状态、Git、目录结构、AGENTS 本身 | lead 起草；human 确认后改；写 `confirmed_by: human` |

## 归档与清理

- 规则废弃：`superseded_by` + `archived`，或移入对应维度的 `archive/`。
- 规则升级：按 `AGENTS.d/decisions/method.md` 记判例；历史由 Git 保存，不再维护独立 history 文件。
- 同一任务内清理：旧路径引用、空目录、失效链接、临时文件。
- 改路径必须同次全局替换，并搜索验证无残留。

## 写作规则

- 一行一条规则；只写可执行约束，不写背景、形容词、口号。
- 全局规则只写一次；角色细节只写 `AGENTS.d/agent/rules/roles.md`，其余用路径引用。
- 入口摘要：`AGENTS.md` 可保留路由、红线与帽子摘要，细则以被引用文件为准；摘要只做导航，不另立规则。
- 表格只做映射；列表只做规则；代码块只放命令与模板。
- 每条门禁必须有命令或检查项；无检查项的规则删除。
- 文档首屏给结论或当前状态；细节后置。
- manifest/JSON/YAML 的结构字段多值用数组；卡头的 `targets`/`labels`/`depends`/`scope`、决策表的 `target` 沿用逗号分隔约定；禁止在结构数据里用逗号串。
- 稳定高频检查必须脚本化：默认跑 `project/tooling/check/check.ps1`（Linux 用 `check.sh`），LLM 只解释失败。
- 证据 = 命令 + 结果摘要 + diff；禁止“应该可以”。
- 新规则先 `draft`；human 确认后 `active`；旧规则 `archived`。

## 禁止

- 新建 README 或第二入口。
- 同一信息写在两个文件；重复内容只保留一处，其余引用。
- 删除历史规则文件；只能 `archived`。
