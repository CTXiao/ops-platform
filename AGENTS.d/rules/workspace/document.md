<!--
status: active
owner: lead
scope: workspace
enforced_by: review
updated: 2026-12-20
-->
# 文档规则

## 文件头

- 文档第一段必须是文件头，字段一行一个：`status`、`owner`、`scope`、`enforced_by`、`updated`。
- 必填 `status`、`owner`、`scope`、`updated`；`enforced_by` 可选（validator/check/review/human）。
- 需求卡用 `status` 表示需求生命周期，字段见 `requirement/card.md`。
- 规则文件禁止写 `mode`、`kind`、`source`。

## 状态

| 状态 | 含义 | 引用规则 |
|---|---|---|
| `draft` | 未完成或未自检 | 可跟踪协作；不进基线；不得作为 REF |
| `active` | 已通过自检 | 可跟踪、可引用 |
| `frozen` | 发布或基线冻结 | 只读；与 tag 或基线 commit 同次 |
| `archived` | 历史保留 | 只读；只作历史引用 |

- 新文档默认 `draft`。
- `draft → active` 必须完成 `rule/writing.md` 自检，并跑 `project/tooling/check/check.ps1`（Linux 用 `project/tooling/check/check.sh`）。
- `active → frozen` 只能由 release 在发布时执行。
- `→ archived` 必须在被替代或规则升级时执行，并写原因与替代关系。
- `frozen`/`archived` 禁止回到 `active`；需要新 `_vNN` 或新 topic，并写 `source`。

## 对象生命周期

| 对象 | 创建 | 更新 | 归档/终止 | 删除 |
|---|---|---|---|---|
| 需求卡 | human 意图，`proposed` | `accepted`、`doing`、执行项 | `done`/`dropped` 后只读并归档 | 不删除；Git 保留 |
| 决策 | 真实取舍，`pending` | `landed`、`superseded`、`withdrawn` | `superseded`/`withdrawn` 后只读 | 不删除行 |
| 规则 | 新约束，`draft` | `active`；原地修订并更新 `updated` | 被替代写 `superseded_by` 并 `archived` | 不删除；Git 保留 |
| manifest | 新实体/工作流/支撑节点声明，`draft` | `active`；与 payload 同次改 | `frozen`/`archived` | 引用清零后才删目录；ID 不复用 |
| 生成清单 | `consistency.py --write` | 重生成 | 随源变化 | 不手工编辑 |
| L3 证据 | 聊天/会议原始记录 | 按需追加 | 需求关闭后按审计价值归档或删除 | 不作为规则来源；不默认读 |

## 变更分级

| 级别 | 范围 | 处理 |
|---|---|---|
| 编辑性 | 错别字、格式、失效链接、无含义变化 | owner 直接改，更新 `updated` |
| 内容性 | 计划、方案、范围、验收、设计决策 | `draft` 直接改；`active` 先出草案，经 review + human 确认 |
| 规范性 | 路径、归属、状态、Git、目录结构、`AGENTS.md` | lead 起草；human 确认后改；写 `confirmed_by: human` |

- 确认后 commit message 必须加 `Human-Confirmed: yes`。
- 变更说明必须写清：旧行为、新行为、影响路径、迁移/回滚方式；无法分级按高一级处理。

## 归档与替代

- 文档废弃必须标 `archived` 并写 `superseded_by`，或移入该 scope 的 `_archive/`；禁止删除。
- 被替代的活跃文档必须写 `superseded_by: <新路径>` 并标 `status: archived`。
- 归档前必须清理引用；同次搜索验证无残留。
- 归档文件必须保留原名；禁止复用已归档文件名。
- 历史由 Git 保存；禁止维护独立 history 文件。
- 需求卡归档见 `requirement/archive.md`；规则 scope 的 `_archive/` 按需创建。
