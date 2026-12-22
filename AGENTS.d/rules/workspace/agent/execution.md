<!--
status: active
owner: lead
scope: workspace/agent
enforced_by: review
updated: 2026-12-20
-->
# 执行与工作流

## 触发

- human 确认需求卡后启动执行会话；执行会话是新会话，不带探索聊天。
- 没有 accepted/doing 卡、没有未完成执行项、卡被 `hold`：不启动。

## 输入

- 必须读取需求卡：目标、非目标、约束、验收、未决、执行项。
- 必须读取卡声明的 `design`（binding 规则）。
- 按需读取当前 diff、测试结果、manifest、日志。
- 禁止默认读历史聊天；卡信息不足必须停下问，禁止回退到聊天猜。

## 阶段

| # | 阶段 | 输入 | 输出/更新 | 门禁 |
|---|---|---|---|---|
| 1 | 接单 | `AGENTS.md`、目标 scope 规则 | 帽子、写范围、工作区状态 | 帽子已声明；路径已登记 |
| 2 | 立契 | human 意图、现有卡/manifest/规则 | `requirements/NNN` | 无验收不 accepted |
| 3 | 设计 | 需求卡、binding 规则 | 规则文件或卡内设计 | 同 subject 单 active |
| 4 | 实现 | accepted/doing 卡 | 代码/manifest、规则、执行项 | 卡为 accepted/doing；manifest-first；规则同次更新 |
| 5 | 验证 | diff | 命令/结果/证据 | 证据齐全 |
| 6 | 评审 | diff、卡、规则、证据 | 评审报告 | 无 blocker；独立 pass |
| 7 | 提交 | diff、证据、`../git/commit.md` | commit；执行项勾选；index | 只 add 任务路径；证据齐全 |
| 8 | 交付/发布 | commit、release 规则 | 交付摘要；release note/tag | release 规则 |

- 每个阶段只写自己的 lane；评审只读，发布不改代码。
- 实现阶段必须同次更新受影响规则；代码改了而规则未改，视为未完成。
- 讨论结论必须落到卡/规则，不能只留在对话。

## 读取 DAG 与 token

- 读取方向：`AGENTS.md` -> 本文件 -> card -> 规则 scope 链。
- 读取判定按目标/角色/动作推导，不读兄弟 scope。
- 需求卡只读一次。
- `project/core/internal/build/check/commands.yaml` 只列项目工具命令。

## 停止条件

- 没有卡，或卡不是 accepted/doing。
- 没有未完成执行项，或执行项不在本会话 owner/hat 下。
- 卡缺少约束/验收/未决信息，无法判断。
- 需要改卡外路径、加新需求、改 binding 规则而未走变更流程。
- 工作区根不符。

## 证据

- 必须保留：检查命令与结果、diff 与未覆盖项、执行项勾选与卡状态变化。
