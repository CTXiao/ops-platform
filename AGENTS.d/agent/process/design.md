<!--
status: active
owner: lead
updated: 2026-12-17
confirmed_by: human
-->
# 设计流程

## 定义

- 设计 = 当前真相；不是需求、不是决策、不是计划。
- 跨需求的设计放 `AGENTS.d/project/platform/design/`；单需求内联在需求卡 `## 设计`。
- 设计只写现在是什么，不写下一步做什么；执行项在需求卡。

## 生命周期

| 状态 | 含义 | 动作 |
|---|---|---|
| `draft` | 新建设计，未评审 | 可改；不得被需求卡引用为最终真相 |
| `active` | 当前有效 | 原地修订并更新 `updated` |
| `superseded` | 被新设计取代 | 写 `superseded_by`，旧文只读 |
| `archived` | 不再适用 | 只读；保留历史 |

- 同一 `scope` 只能有一份 `active`；整体换方案时新建文件，不覆盖旧文。
- 局部修订直接改 `active` 文件；换方案才新建并写 `superseded_by`。
- 不删除旧设计；由状态与 Git 保留历史。

## 文件头

```text
<!--
status: active
owner: dev
updated: 2026-12-17
scope: server_acceptance
requirements: 005
superseded_by: —
-->
```

- 必填：`status`、`owner`、`updated`、`scope`、`requirements`。
- `requirements` 列出使用本设计的需求号；需求卡的 `design:` 必须指回本文件。
- `superseded_by` 只在 `superseded`/`archived` 时填写。

## 关系

- 需求卡 `design:` → 设计文件；设计 `requirements:` → 需求号；双向由 `consistency.py` 校验。
- 决策是设计选择的判例；设计正文不复制决策表，只引用决策 ID。

## 禁止

- 不写计划、执行项、待办。
- 不复制需求卡的目标/范围/验收。
- 不保留两份同 `scope` 的 `active` 设计。
