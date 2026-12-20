<!--
status: active
owner: lead
scope: workspace/document
enforced_by: review
updated: 2026-12-20
-->
# 文档生命周期

## 文件头

规则文件第一段必须是：

```text
<!--
status: active
owner: lead
scope: requirement
enforced_by: consistency
updated: 2026-12-20
-->
```

- 必填：`status`、`owner`、`scope`、`updated`；`enforced_by` 可选（validator/check/review/human）。
- 需求卡用 `status` 表示需求生命周期，字段见 `../requirement/card.md`。
- 规则文件不写 `mode`、`kind`、`source`；规则自包含。

## 状态

| 状态 | 含义 | 引用规则 |
|---|---|---|
| `draft` | 未完成或未自检 | 可跟踪协作；不进基线；不得作为 REF |
| `active` | 已通过自检 | 可跟踪、可引用 |
| `frozen` | 发布或基线冻结 | 只读；与 tag 或基线 commit 同次 |
| `archived` | 历史保留 | 只读；只作历史引用 |

- 新文档默认 `draft`。
- `draft → active`：完成本文件与 `writing.md` 自检，并跑 `project/tooling/check/check.ps1`（Linux 用 `project/tooling/check/check.sh`）。
- `active → frozen`：仅 release 在发布时执行。
- `→ archived`：被替代或规则升级；写原因与替代关系。
- `frozen`/`archived` 不回 `active`；需要新 `_vNN` 或新 topic，写 `source`。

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

- 确认后 commit message 加 `Human-Confirmed: yes`。
- 变更说明写清：旧行为、新行为、影响路径、迁移/回滚方式；无法分级按高一级处理。
