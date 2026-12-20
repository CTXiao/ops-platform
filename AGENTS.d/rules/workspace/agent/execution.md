<!--
status: active
owner: lead
scope: workspace/agent
enforced_by: review
updated: 2026-12-20
-->
# 执行与工作流

## 触发

- human 确认需求卡后，用 `/ops-build <需求号>` 启动执行会话；执行会话是新会话，不带探索聊天。
- 没有 accepted/doing 卡、没有未完成执行项、卡被 `hold`：不启动。

## 输入

- 必须读取需求卡：目标、非目标、约束、验收、未决、执行项。
- 必须读取卡声明的 `design`（binding 规则）与 `decisions`。
- 按需读取当前 diff、测试结果、manifest、日志。
- 禁止默认读历史聊天；卡信息不足必须停下问，禁止回退到聊天猜。

## 阶段

| # | 阶段 | 输入 | 输出/更新 | 门禁 |
|---|---|---|---|---|
| 1 | 接单 | `AGENTS.md`、目标 scope 规则 | 帽子、写范围、工作区状态 | 帽子已声明；路径已登记 |
| 2 | 立契 | human 意图、现有卡/manifest/规则/决策 | `requirements/NNN`；可选 decision | 无验收不 accepted |
| 3 | 设计 | 需求卡、binding 规则、决策 | 规则文件或卡内设计 | 同 subject 单 active |
| 4 | 实现 | accepted/doing 卡 | 代码/manifest、执行项 | `/ops-build <req>`；manifest-first |
| 5 | 验证 | diff、`../project/validation.md` | 命令/结果/证据 | `check.ps1` 通过 |
| 6 | 评审 | diff、卡、规则、证据 | 评审报告 | 无 blocker；独立 pass |
| 7 | 提交 | diff、证据、`../git/commit.md` | commit；执行项勾选；index | 只 add 任务路径；全量门禁 |
| 8 | 交付/发布 | commit、release 规则 | 交付摘要；release note/tag | release 规则 |

- 每个阶段只写自己的 lane；评审只读，发布不改代码。
- 讨论结论必须落到卡/decision/规则，不能只留在对话。

## 命令面

| 命令 | skill | 新会话 | 帽子 | 允许输入 | 说明 |
|---|---|---|---|---|---|
| `/ops-build <req>` | `ops-build` | 是 | dev | 需求号 | 从卡执行；不接受自由文本需求 |
| `/ops-review <req>` | `ops-review` | 是 | review | 需求号/commit | 只读评审，写报告 |
| `/ops-status` | `ops-status` | 否 | 任意 | 无 | 实时输出状态，不落文件 |
| `/ops-publish <version>` | `ops-publish` | 是 | release | 版本号 | 写发布说明、打 tag |
| `/ops-archive <path>` | `ops-archive` | 是 | lead | 路径 | 归档/替代，不删除 |
| `/req`、`/decision`、`/design` | — | 否 | lead/dev | 对话 | 产生意图/规范，不能无输入 |

- 命令统一前缀 `ops-`；不新增同义命令。
- 命令只带标识，不携带需求正文；正文在卡里。
- 帽子由执行会话按步骤声明/切换；命令只校验当前帽。
- 命令缺卡、卡状态不对、帽子不对：fail-closed。

## 门禁分档

| 档 | 命令 | 用途 |
|---|---|---|
| quick | `powershell -NoProfile -File project/tooling/check/check.ps1 -Quick`（Linux：`project/tooling/check/check.sh -q`） | 只读评审、前置判定、改完自查；跳过 go 与前端，目标 < 15s |
| 全量 | `powershell -NoProfile -File project/tooling/check/check.ps1`（Linux：`project/tooling/check/check.sh`） | 提交前、交付前；含 `go test/build` 与 `npm build` |

- 两档的 validate、consistency、`git diff --check` 输出一致；quick 只少 go 与前端两段。
- quick 绿不等于可交付：改动触及 `project/core/` 时，交付前必须跑全量。
- `/ops-publish`、`/ops-archive`、`/ops-review` 执行前先跑 `python project/tooling/check/preflight.py <子命令>`；退出码 0 通过、1 阻断、2 用法错误。

## 读取 DAG 与 token

- 读取方向：`AGENTS.md` -> 本文件 -> skill -> card -> 规则 scope 链。
- 读取判定按目标/角色/动作推导，不读兄弟 scope。
- 本文件命令表是索引，不是“必须读 skill”；skill 可以读本文件，本文件不反向要求读 skill。
- skill 不读其他 skill；规则不要求读 skill；需求卡只读一次。
- 本文件是 ops 命令唯一权威源；`project/tooling/check/commands.yaml` 只列项目工具命令。

## skill 边界

- skill 只放 `.agents/skills/ops-*/` 目录，只被当前工作区发现。
- skill 只保留命令特有内容：输入校验、帽子、preflight、停止条件、输出。
- skill 用 `disable-model-invocation: true`、`user-invocable: true`；检查 Git 根、`AGENTS.md`、卡路径。
- skill 只允许写 `project/`、`AGENTS.d/`、`outputs/` 中已登记路径。

## 停止条件

- 没有卡，或卡不是 accepted/doing。
- 没有未完成执行项，或执行项不在本会话 owner/hat 下。
- 卡缺少约束/验收/未决信息，无法判断。
- 需要改卡外路径、加新需求、改 binding 规则而未走变更流程。
- 工作区根不符，或 skill/命令不在本工作区。

## 证据

- 必须保留：门禁命令与结果、diff 与未覆盖项、执行项勾选与卡状态变化。
