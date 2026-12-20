<!--
status: active
owner: lead
scope: workspace/requirement
enforced_by: consistency
updated: 2026-12-20
confirmed_by: human
-->
# 需求卡

## 定位

- 需求卡是唯一需求来源与交接对象；禁止新建 handoff 文件。
- 卡文件名必须是 `requirements/<NNN>_<topic>.md`；编号三位补零、只递增、不复用。
- 卡按时间线自上而下记录全部信息：每轮先 human 原话，再归纳，再 AI 分析；旧轮次只追加、不改写。
- 卡必须让未参与讨论的新会话判断：做什么、不做什么、为什么、约束、验收、未决。
- 每条事实、约束、取舍必须能追溯到 human 原话、规则、代码或命令。
- 不得复制规则正文；只引用 ID 或路径。

## 创建即完整

- 不设 `proposed`：与 human 在多轮对话中收敛后一次性建卡；建卡即 `accepted`。
- human 未确认前不建卡；不建“待确认”占位卡。
- 建卡必须同时满足：卡头必填字段齐全、`## 时间线` 至少一轮、`## 标准需求卡` 必填键齐全、至少一条执行项、验收可执行可判定。
- 缺任一项的卡不得创建；已存在的由 `consistency.py` 报错；状态机见 `status.md`。
- `batch` 小于 `B06` 的存量卡保持原格式，不迁移、不修复；校验走 legacy 解析。

## 卡头

| 字段 | 必填 | 说明 |
|---|---|---|
| `status` | 是 | `accepted\|doing\|done\|dropped`，生命周期见 `status.md` |
| `owner` | 是 | 卡 owner，取 `lead\|dev\|review\|release\|human` |
| `batch` | 是 | 交付分组 `BNN`，语义见 `batch.md` |
| `labels` | 是 | 分类标签，逗号分隔 |
| `priority` | 是 | `p0\|p1\|p2` |
| `hats` | 是 | 执行帽集合，逗号分隔 |
| `actions` | 是 | 动作集合（design/migrate/implement/verify/commit/release），逗号分隔 |
| `targets` | 是 | `agent\|project\|workspace`，逗号分隔；第一个为主 target，仅用于清单分组 |
| `updated` | 是 | 当天日期 `YYYY-MM-DD`；任何改卡同步更新，不写未来日期 |
| `depends` | B06+ | 同组卡号，逗号分隔；无依赖写 `—`；禁止跨组依赖 |
| `scope` | B06+ | 本卡允许改动的路径 glob，逗号分隔；不确定时写目录，不写“全部” |
| `source` | 是 | 来源指针，不代替原始要求 |
| `design` | 否 | binding 规则文件路径，相对 `rules/workspace/`；无写 `—` |
| `hold` | 否 | 暂缓原因文本；只能用于 `accepted`/`doing` |

- `targets`/`hats`/`actions` 是卡级任务包络；执行项用 `target=… | hat=… | action=…` 收窄。
- `scope` 在立契时写死，用于组内排序与冲突判定；改范围必须同次改卡。

## 时间线

- 每轮 human 输入生成一个 `### R<N> · <YYYY-MM-DD HH:MM> · human` 小节，按发生顺序追加，N 从 1 递增。
- 每轮必须三段且顺序固定：`**原始表达（逐字）**`、`**归纳**`、`**AI 分析**`。
- 原始表达逐字收录本轮 human 的全部文字，含错别字、标点、列表符号与语气词；不得改写、删减、跨轮合并；多行逐行加 `>`。
- 归纳固定四类：背景、目的、要求、约束；human 未提供的类写 `—`。
- AI 分析是单个 JSON 代码块，固定键 `basis`（依据的规则/路径/命令）、`judgement`（判断）、`impact`（影响面）、`open`（未决）；只写分析，不写方案定稿。
- 轮次只追加；修正前轮结论写新轮次，不改前轮文字。

## 标准需求卡

- 卡末尾唯一 `## 标准需求卡` 小节，内含单个代码块，是结构化字段的唯一来源。
- 必填键：`background`、`purpose`、`goals`、`non_goals`、`hard_constraints`、`acceptance`、`execution_items`、`rounds`。
- 可选键：`rejected_options`、`rule_impact`、`read_decision`、`plan`、`open_questions`。
- `acceptance` 每条可执行、可判定，不得写“应该可以”。
- `execution_items` 每项必须有 `title`、`owner`、`status`、`acceptance`；`status` 取 `open|doing|blocked|done`；`blocked` 另需 `blocked_by`（三位卡号）。
- 卡头持有 `status/owner/batch/labels/priority/targets/hats/actions/updated/depends/scope/source/design/hold`；JSON 不得重复这些事实。
- JSON 必须合法：单块、无注释、无尾逗号；解析失败即卡不完整。

## 章节

- 卡内只允许 `## 时间线` 与 `## 标准需求卡` 两个二级章节。
- 其余信息放 JSON 对应键或轮次小节；确需补充放 `open_questions`，不新增章节。

## 粒度

- 一次沟通或一份需求初稿，最终只产生需求卡：一张或多张；不额外生成 design/spec 文档。
- 一张卡装一个连贯意图；拆卡条件：独立验收、独立 owner/hats、独立生命周期、scope 可独立交付。
- 不因为多 target/多 hats 拆卡；卡级用集合，执行项收窄。
- 规则进 `rules/`；背景、方案、备选、思考过程留在卡内。

## 分类

| 分类 | 判断 | 落点 |
|---|---|---|
| `feature` | 已有实体新增能力 | 现有实体 `features` |
| `type` | 同一概念，只变协议/字段/认证方式 | 已有概念的 type 扩展 |
| `entity` | 独立生命周期、owner、存储/审计 | 新叶子实体 |
| `concept` | 跨实体复用，需全局生命周期/安全边界 | 新全局 owner + 唯一模型 |

- 判定必须依次：查清单与 manifest 能否复用 → 定分类并说明为什么不是其他三类 → 第二来源检查 → 反例测试 → 定唯一 owner/model/扩展点/权限边界 → 写 manifest diff。

## 登记

1. 运行 `python project/tooling/scaffold/scaffold.py req <topic>` 生成卡与编号。
2. 改卡头字段；按本规则补时间线与 JSON 标准卡；补齐执行项后再落盘。
3. 运行 `python project/tooling/check/consistency.py --write` 重生成清单。

- 需求只能由 human 提出；human 未确认前不得建卡。
- 建卡即 `accepted`，不得先建后补。
- 清单 `requirements/index.md` 是生成物，禁止手改；只列 active 卡。
