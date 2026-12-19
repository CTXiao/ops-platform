<!--
status: active
owner: lead
updated: 2026-12-18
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
- 原始聊天是 L3 证据，不默认进执行上下文；需要时按引用检索。

## 主线

```text
human 请求 / 讨论
-> 需求卡（requirements/NNN_topic.md，卡头 front matter）
-> 执行项（卡内 `## 执行项`，带 owner/状态/验收）
-> 新执行会话 + 命令（/ops-build <req>）
-> 实现 + 验收
-> 勾选执行项 + 需求状态 done
-> 生成清单（consistency.py --write）
```

- 讨论结论必须转成需求卡，不能只留在对话。
- 一次讨论产生的一批需求用同一 `batch`，便于追溯来源。
- 需求只能由 human 提出或确认；agent 可起草 `proposed`，不得自行改 `accepted`。
- 清单 `index.md` 是生成物，不手工编辑。

## 需求卡规则

- 必须让未参与讨论的新会话判断：做什么、不做什么、为什么、约束、验收、未决。
- 每条事实、约束、取舍必须能追溯到 human 原话、decision、design、spec、代码或命令。
- 不得复制 decision/design/spec 正文；只引用 ID 或路径。
- 必须声明执行会话的必读/按需/不读范围；未声明视为不完整。
- 卡头必填 `updated`（当天日期，任何改卡同步更新）；`depends`、`scope` 在立契时写死，用于组内排序与冲突判定。
- 暂缓卡写 `hold: DNNNN`（指向暂缓决策）；挂起卡不得启动执行，恢复时清 `hold` 并重写范围与执行项。
- 未决问题必须显式列出；执行会话遇到未决问题必须停，不得猜。
- 没有可执行验收条件的需求，不得转 `accepted`。
- 不规定章节、字段数、条数；按内容组织，但必须满足本规则。
- 不承载完整聊天；聊天是 L3 证据，不是执行上下文。
- 需求卡就是交接对象；不新建 handoff 文件。

## 分组

`batch` 是交付分组，不只是标签：组内顺序、并发与准入以它为单位判定（D0013、需求 021）。

- **语义**：`B00`–`B05` 是历史交付批次（legacy，闭组、不再收新卡，允许既有 `accepted`/`doing` 卡收尾）；`B06` 及以后是「一次定稿的会话分组」，立契时写死 `depends`、`scope`。
- **组状态**（由卡派生，不单独存盘）：`planning` 全 `proposed`；`ready` 有 `accepted`、无 `doing`；`landing` 有 `doing`；`landed` 全 `done`/`dropped`。
- **唯一 landing**：`B06` 及以后同时最多 1 个组处于 `landing`；`ready` 组只排队，不得启动执行；新组进 `landing` 前，前一组必须 `landed` 或显式 on-hold。
- **组内顺序**：按 `depends` 拓扑排序；同一波次要 `depends` 已满足且 `scope` 不相交。
- **冲突判定**：`scope` 路径相同、互为父子目录、或共享热点文件（`index.md`、`Makefile`、`execution.md`、`requirement.md`、`check.ps1`）都算冲突；冲突卡串行。
- **跨组禁止**：`depends` 只能指向同组卡；跨组依赖由 `consistency.py` 报错。legacy 组不再收新卡靠人工判断，机检覆盖批次号格式、依赖同组、成环、唯一 landing。
- **视图与命令**：`index.md` 的「## 分组」随卡生成；`python project/tooling/check/status.py --group B06` 输出波次与串行原因；`/ops-deliver <batch> --plan` 是同一能力的只读命令入口。
- **挂起**：`hold` 卡仍计入组与波次，但不作为「下一张可执行」；恢复时清 `hold`。

示例（B06）：

| 卡 | depends | scope 摘要 | 波次 |
|---|---|---|---|
| 017 | — | status.py、Makefile、commands.yaml | 1 |
| 018 | — | requirement.md、模板、00x/01x 卡 | 1 |
| 019 | 017,018 | consistency.py、check.ps1、status.py | 2 |
| 020 | 017,019 | preflight.py、commands.yaml、三个 SKILL | 3 |
| 021 | 017,018,019,020 | requirement.md、consistency.py、status.py、Makefile | 4 |

017 与 018 同波次：无依赖且 `scope` 不相交。019 起逐张串行，因为依赖链本身就把它们排开了。

## 登记需求

1. `python project/tooling/scaffold/scaffold.py req <topic>` 生成卡与编号（工作区根执行）。
2. 改卡头：`status`、`owner`、`batch`、`labels`、`priority`、`targets`、`updated`、`depends`、`scope`、`source`、`design`、`decisions`。
   - `updated`：当天日期 `YYYY-MM-DD`；任何改卡（含勾执行项）同步更新，不写未来日期。
   - `depends`：同组卡号，逗号分隔（如 `017,018`）；无依赖写 `—`；禁止跨组依赖。
   - `scope`：本卡允许改动的路径 glob，逗号分隔（如 `project/tooling/check/status.py`）；不确定时写目录，不写“全部”。
   - `targets`：`agent|project|workspace`，逗号分隔；至少一个，第一个为主 target，决定卡在 index 的维度。
   - `hold`：暂缓时写决策号（如 `D0015`）；恢复时写 `—`；只能用于 `accepted`/`doing`。
3. 按 `## 需求卡规则` 写正文；不按固定模板填章节。
4. 重生成清单：`python project/tooling/check/consistency.py --write`（工作区根；等价 `make -C project index`）；校验：`project/tooling/check/check.ps1`。
5. 没有可执行验收的需求不得转 `accepted`。

## 拆执行项

- 需求进入实施时，在卡内 `## 执行项` 增加一行：`- [ ] 标题 | owner=… | 状态=open|doing|blocked | 验收=…`。
- 一条需求可拆多条；同一执行项只归属一条需求。
- 没有需求就没有执行项；临时结构清理也要先登记需求。
- 完成后勾选 `[x]`；需求 `done` = 全部执行项勾选且验收通过。

`状态=blocked` 时必填 `阻塞=`（依赖的需求号，如 `阻塞=009`）；`解除=` 写解除条件或依赖需求号，可选。字段之外的原因说明仍写缩进的证据行，脚本只读字段：

```text
- [ ] 插件与内置统一模型 | owner=dev | 状态=blocked | 阻塞=009 | 解除=009 | 验收=同一 manifest 模型可加载插件
```

## 执行入口

- 开发只从 `accepted`/`doing`、无 `hold`、且至少有一个未完成执行项的卡开始，不从聊天直接改代码。
- 执行会话用新会话 + `/ops-build <需求号>`；命令只带需求号，不带自由文本。
- 执行会话只读卡和卡声明的必读链接；不默认读探索聊天。
- 信息不足：停下，向 human 提具体问题；不回退到聊天猜。
- 命令或 skill 必须校验工作区根、`AGENTS.md`、卡路径；不满足即停止。
- 详细步骤见 `AGENTS.d/agent/methods/execution.md`。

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
- 跨帽流程规则只有一个来源；AGENTS/角色细则只引用，不复制。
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
- 执行会话缺少卡或卡不完整。

## 反模式

- 讨论完只改代码，不登记需求；
- 只写“下一步”不落到需求卡；
- 先写代码，再补模型；
- 每个模块自建 credential/notification/config 目录；
- 用文档清单代替 manifest 单一来源；
- 把聊天全文塞进需求卡或执行上下文。

## 引用

- `AGENTS.md` §3；`AGENTS.d/agent/methods/execution.md`、`decision.md`、`design.md`；`AGENTS.d/requirements/<NNN>_<topic>.md`；`AGENTS.d/project/spec/manifest.md`。
