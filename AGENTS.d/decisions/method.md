<!--
status: active
owner: lead
updated: 2026-12-17
confirmed_by: human
-->
# 决策流程

## 定义

- 决策 = 在真实备选中选定一个方案，并记录理由、被否方案、落点。
- 决策不是需求、不是规则、不是设计；规则是命令，决策是判例。
- 只记录跨需求、难回滚、会被再次问到的选择；局部取舍写需求卡 `## 决策`。

## 何时记录

- 需求确认前的选型；设计中的方案取舍；落地时的降级/替代。
- 只有一个合理方案、可随时回退、只影响单张需求卡的，不记。
- 一个需求可以没有 decision；一个 decision 可以服务多个需求。

## 格式

- 唯一来源：`AGENTS.d/decisions/decision.md`。
- ID 四位补零：`D0001`；只追加、不重排、不复用。
- 必填：日期、target、决策、理由、被否方案、落点、状态、来源需求；备注可选。
- 日期用 `YYYY-MM-DD`，表内按日期与 ID 排序。
- 来源需求必须是已存在的需求号；禁止 `platform` 之类笼统来源。
- `target` 取 `agent|project|workspace`，逗号分隔；每行至少一个。
- 落点写真实路径；规则、代码、需求卡都可以是落点，但必须存在。

## 状态

| 状态 | 含义 | 门禁 |
|---|---|---|
| `pending` | 已决定，尚未落地 | 来源需求下必须有未完成执行项 |
| `landed` | 已写入规则/代码 | 落点路径必须存在 |
| `superseded` | 被新决策取代 | 新行写新 ID，旧行不改；备注写被谁取代 |
| `withdrawn` | 从未落地即放弃 | 备注写原因；不删除行 |

- `withdrawn` 是文本状态，不是文件；不要建 `withdrawn.md`。
- 落地后被推翻用 `superseded`，不是 `withdrawn`。
- 不删除历史行；需要隐藏时靠状态与备注。

## 与需求、设计的关系

- 需求卡记录“要做什么”；决策记录“为什么选这个”；设计记录“现在是什么”。
- 需求卡用 `decisions:` 引用本表；设计用 `requirements:` 反向引用需求。
- 需求卡生成不结束决策生命周期；决策在 `landed` 后才不算待办，在 `superseded`/`withdrawn` 后才终止。

## 门禁

- `tooling/check/consistency.py` 校验 ID、日期、来源、落点、pending 执行项、withdrawn 备注。
- 新增决策同次更新落点；不能落地的挂执行项。
- 决策变更属于内容性变更，按 `AGENTS.d/workspace/methods/document.md` 处理。
