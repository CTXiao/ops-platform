<!--
status: active
owner: lead
updated: 2026-12-17
confirmed_by: human
-->
# 需求流程

## 触发

- human 提出新需求、改变范围、或确认一份讨论结论。
- 发现与现有需求重叠、冲突、或缺验收条件。

## 输入

- human 的来源、背景、约束与期望结果。
- 现有需求卡、manifest、design、decision，用于判重与判冲突。
- 讨论中提出的备选方案与被否方案；需要长期保留的取舍写 `decision.md`。

## 主线

```text
human 请求 / 讨论
-> 需求卡（requirement/NNN_topic.md，卡头 front matter）
-> 执行项（卡内 `## 执行项`，带 owner/状态/验收）
-> 实现 + 验收
-> 勾选执行项 + 需求状态 done
-> 生成清单（make index）
```

- 讨论结论必须转成需求卡，不能只留在对话。
- 一次讨论产生的一批需求用同一 `batch`，便于追溯来源。
- 需求只能由 human 提出或确认；agent 可起草 `proposed`，不得自行改 `accepted`。
- 清单 `index.md` 是生成物，不手工编辑。

## 登记需求

1. `python tooling/scaffold/scaffold.py req <topic>` 生成卡与编号。
2. 改卡头：`status`、`owner`、`batch`、`labels`、`priority`、`source`。
3. 写正文：目标、范围（含/不含）、验收、关联。
4. `make index` 重生成清单；`make check` 校验。
5. 没有可执行验收的需求不得转 `accepted`。

## 拆执行项

- 需求进入实施时，在卡内 `## 执行项` 增加一行：`- [ ] 标题 | owner=… | 状态=open|doing|blocked | 验收=…`。
- 一条需求可拆多条；同一执行项只归属一条需求。
- 没有需求就没有执行项；临时结构清理也要先登记需求。
- 完成后勾选 `[x]`；需求 `done` = 全部执行项勾选且验收通过。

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
- 对应的卡内执行项；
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
- 只写“下一步”不落到需求卡；
- 先写代码，再补模型；
- 每个模块自建 credential/notification/config 目录；
- 用文档清单代替 manifest 单一来源。

## 引用

- `AGENTS.md` §4.1；`AGENTS.d/agent/process/decision.md`、`design.md`；`AGENTS.d/project/platform/requirement/<NNN>_<topic>.md`；`AGENTS.d/agent/spec/manifest.md`。
