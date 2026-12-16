<!--
status: active
owner: lead
updated: 2026-12-16
confirmed_by: human
-->
# 需求流程

## 触发

- human 提出新需求、改变范围、或确认一份讨论结论。
- 发现与现有需求重叠、冲突、或缺验收条件。

## 主线

```text
human 请求 / 讨论
-> 需求清单登记（requirement/index.md）
-> 需求卡（可选，requirement/NNN_topic.md）
-> 执行项（status/backlog.md，引用需求 ID）
-> 实现 + 验收
-> 需求状态 done
```

- 讨论结论必须转成需求，不能只留在对话。
- 一次讨论产生的一批需求登记为同一批次（`Bxx`），便于追溯来源。
- 需求只能由 human 提出或确认；agent 可起草 `proposed`，不得自行改 `accepted`。

## 登记需求

1. 在 `requirement/index.md` 追加一行：ID、标题、状态、owner、批次、验收摘要、backlog。
2. 需要正文（范围、约束、多验收项）时建卡 `NNN_<topic>.md`，链接回清单。
3. 状态只在清单维护；卡内不写状态，避免两处漂移。
4. 没有可执行验收的需求不得转 `accepted`。

## 拆执行项

- 需求进入实施时，在 `status/backlog.md` 增加条目，写 `需求：<ID>`。
- 一条需求可拆多条；同一执行项只归属一条需求。
- 无需求的执行项不允许存在；临时结构清理也要先登记需求。
- 需求 `done` = 其全部 backlog 条目完成且验收通过。

## 分类

需求落地前仍按四类判定：`feature`、`type`、`entity`、`concept`。

| 分类 | 判断 | 落点 |
|---|---|---|
| `feature` | 已有实体新增能力 | 现有实体 `features` |
| `type` | 同一概念，只变协议/字段/认证方式 | 已有概念的 type 扩展 |
| `entity` | 独立生命周期、owner、存储/审计 | 新叶子实体 |
| `concept` | 跨实体复用，需全局生命周期/安全边界 | 新全局 owner + 唯一模型 |

口诀：生命周期/存储/审计相同、只是协议不同 → `type`；只是某个对象多一个动作 → `feature`；独立生命周期/owner/安全边界 → `entity`/`concept`。

## 判定步骤

1. 查需求清单与现有 manifest，能否复用或扩展。
2. 判定四分类之一，写清楚为什么不是其他三类。
3. 做第二来源检查：是否新增同义表、目录、字段、生命周期或审计。
4. 做反例测试：再模拟一种类型，模型是否仍不需要改表/改目录。
5. 定唯一 owner、唯一模型、type 扩展点、权限/审计边界。
6. 写 manifest diff；没有 manifest diff 不进入实现。

## 闸门

- 同一概念只允许一个 owner、一个模型、一个生命周期、一个存储/审计边界。
- 协议/字段差异只允许 type 扩展，不得新建表、目录、轮换/审计逻辑。
- 模块只能声明 type 和绑定，不能复制同义模型。
- 新增表/目录/字段必须说明为什么不能复用。
- 跨角色流程规则只有一个来源；AGENTS/角色规则只引用，不复制。
- 概念清单由 manifest 派生；禁止手工维护静态注册表。

## 输出

- 需求清单行 + 可选需求卡；
- 对应的 backlog 条目；
- manifest diff；
- 至少一个第二种类型/反例测试结果；
- 被拒绝方案及原因。

## 停止条件

- 需求没有验收条件；
- 边界、owner、生命周期、审计任一不清；
- 需要第二张表/第二个目录/第二套生命周期；
- 无法给出第二种类型测试；
- 与现有需求冲突但未裁决。

## 反模式

- 讨论完只改代码，不登记需求；
- backlog 直接写“下一步”，不挂需求；
- 先写代码，再补模型；
- 每个模块自建 credential/notification/config 目录；
- 用文档清单代替 manifest 单一来源。

## 引用

- `AGENTS.md` §4.1、§4.4；`AGENTS.d/project/platform/requirement/index.md`；`AGENTS.d/project/platform/status/backlog.md`；`AGENTS.d/project/platform/spec/manifest.md`。
