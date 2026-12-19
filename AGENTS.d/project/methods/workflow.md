<!--
status: active
owner: lead
updated: 2026-12-18
confirmed_by: human
-->
# 通用工作流

## 触发

- 新任务、交接、或 human 确认需求卡后。

## 顺序

| # | 阶段 | 输入 | 输出/更新 | 门禁 |
|---|---|---|---|---|
| 1 | 接单 | 本文件、`AGENTS.md`、目标文档 | 帽子、写范围、工作区状态 | 帽子已声明；路径已登记 |
| 2 | 立契 | human 意图、现有卡/manifest/design/decision | `requirements/NNN`；可选 decision | `AGENTS.d/requirements/method.md`；无验收不 accepted |
| 3 | 设计 | 需求卡、design、spec、decision | design 文档或卡内设计 | `AGENTS.d/project/methods/design.md`；同 scope 单 active |
| 4 | 实现 | accepted/doing 卡、design、spec | 代码/manifest、执行项 | `/ops-build <req>`；manifest-first；`check.ps1` |
| 5 | 验证 | diff、`spec/validation.md` | 命令/结果/证据 | `check.ps1` 通过 |
| 6 | 评审 | diff、卡、design、spec、证据 | 评审报告 | 无 blocker |
| 7 | 提交 | diff、证据、`AGENTS.d/workspace/rules/git.md` | commit；执行项勾选；index | 只 add 任务路径；全量门禁 |
| 8 | 交付/发布 | commit、release 规则 | 交付摘要；release note/tag | release 规则 |

## 支线

- 变更：`AGENTS.d/project/methods/change.md`。
- 诊断：`AGENTS.d/project/methods/diagnosis.md`。
- 新实体/文档骨架：`AGENTS.d/project/spec/scaffold.md`。
- 归档/替代：`AGENTS.d/workspace/methods/document.md`。

## 规则

- 没有需求卡，不进入实现。
- 没有 accepted/doing 卡，不启动 `/ops-build`。
- 每个阶段只写自己的 lane；评审只读，发布不改代码。
- 讨论结论必须落到卡/decision/design/spec，不能只留在对话。

## 引用

- `AGENTS.md` §2；`AGENTS.d/requirements/method.md`、`AGENTS.d/project/methods/`、`AGENTS.d/agent/rules/`、`AGENTS.d/workspace/rules/`。
