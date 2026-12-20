<!--
status: active
owner: lead
scope: workspace/requirement
enforced_by: consistency
updated: 2026-12-20
-->
# 需求卡

## 定位

- 需求卡是唯一需求来源与交接对象；不新建 handoff 文件。
- 卡必须让未参与讨论的新会话判断：做什么、不做什么、为什么、约束、验收、未决。
- 每条事实、约束、取舍必须能追溯到 human 原话、decision、规则、代码或命令。
- 不得复制决策/规则正文；只引用 ID 或路径。
- 没有可执行验收条件的需求，不得转 `accepted`。

## 卡头

| 字段 | 必填 | 说明 |
|---|---|---|
| `status` | 是 | `proposed\|accepted\|doing\|done\|dropped`，生命周期见 `status.md` |
| `owner` | 是 | 卡 owner，取 `lead\|dev\|review\|release\|human` |
| `batch` | 是 | 交付分组 `BNN`，语义见 `batch.md` |
| `labels` | 是 | 分类标签，逗号分隔 |
| `priority` | 是 | `p0\|p1\|p2` |
| `hats` | 新卡是 | 执行帽集合，逗号分隔；旧卡按触碰迁移 |
| `actions` | 新卡是 | 动作集合（design/migrate/implement/verify/commit/release），逗号分隔 |
| `targets` | 是 | `agent\|project\|workspace`，逗号分隔；第一个为主 target，仅用于清单分组 |
| `updated` | 是 | 当天日期 `YYYY-MM-DD`；任何改卡同步更新，不写未来日期 |
| `depends` | B06+ | 同组卡号，逗号分隔；无依赖写 `—`；禁止跨组依赖 |
| `scope` | B06+ | 本卡允许改动的路径 glob，逗号分隔；不确定时写目录，不写“全部” |
| `source` | 是 | 来源指针，不代替原始要求 |
| `design` | 否 | binding 规则文件路径，相对 `rules/workspace/`；无写 `—` |
| `decisions` | 否 | 决策 ID，逗号分隔 |
| `hold` | 否 | 暂缓决策号 `DNNNN`；只能用于 `accepted`/`doing` |

- `targets`/`hats`/`actions` 是卡级任务包络；执行项用 `target=… | hat=… | action=…` 收窄。
- `scope` 在立契时写死，用于组内排序与冲突判定；改范围必须同次改卡。

## 章节

- `## 背景与原始要求`：`### 原始表述`（含义性原话）、`### 背景`、`### 硬约束`、`### 已否方案`。
- `## 问题`、`## 结论` 或 `## 目标`、`## 非目标`。
- `## 规则影响`：新增/修改/删除的规则 scope；没有变化写“无”。
- `## 读取判定`：目标、hats、动作；不写静态读取路径表。
- `## 验收`：逐条映射原始硬约束，可执行、可判定。
- `## 执行项`：格式见 `execution.md`。
- `## 未决`：显式列出；执行会话遇到未决必须停。
- `## 其他约束`：内容放不进现有章节时新增，不删信息。

- 格式化是加法，不是过滤器；硬约束保留精确术语（如 `SQLite3`、`禁止 README`、`单数 project`），不把“必须”改写成“建议”。
- 原始要求与当前方案分开写，避免方案覆盖原始诉求。

## 粒度

- 一次沟通或一份需求初稿，最终只产生需求卡：一张或多张；不额外生成 design/spec/decision 文档。
- 一张卡装一个连贯意图；拆卡条件：独立验收、独立 owner/hats、独立生命周期、scope 可独立交付。
- 不因为多 target/多 hats 拆卡；卡级用集合，执行项收窄。
- 跨卡决策进 `requirements/decision.md`；规则进 `rules/`；背景/计划/备选留在卡内。

## 分类

| 分类 | 判断 | 落点 |
|---|---|---|
| `feature` | 已有实体新增能力 | 现有实体 `features` |
| `type` | 同一概念，只变协议/字段/认证方式 | 已有概念的 type 扩展 |
| `entity` | 独立生命周期、owner、存储/审计 | 新叶子实体 |
| `concept` | 跨实体复用，需全局生命周期/安全边界 | 新全局 owner + 唯一模型 |

- 口诀：生命周期/存储/审计相同、只是协议不同 → `type`；只是某个对象多一个动作 → `feature`；独立生命周期/owner/安全边界 → `entity`/`concept`。
- 判定步骤：查清单与 manifest 能否复用 → 定分类并说明为什么不是其他三类 → 第二来源检查 → 反例测试 → 定唯一 owner/model/扩展点/权限边界 → 写 manifest diff。

## 登记

1. 运行 `python project/tooling/scaffold/scaffold.py req <topic>` 生成卡与编号。
2. 改卡头字段；按本规则写正文。
3. 运行 `python project/tooling/check/consistency.py --write` 重生成清单。
4. 运行 `project/tooling/check/check.ps1` 校验；失败按诊断流程处理。

- 需求只能由 human 提出或确认；agent 可起草 `proposed`，不得自行改 `accepted`。
- 清单 `requirements/index.md` 是生成物，禁止手改；只列 active 卡。
