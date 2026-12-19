<!--
status: active
owner: lead
updated: 2026-12-17
confirmed_by: human
-->
# 从需求卡执行

> 本文件是共享契约；每个命令的执行细节在 `.agents/skills/ops-<verb>/SKILL.md`，skill 只做执行绑定，不复制本文件规则。

## 触发

- human 确认需求卡后，用 `/ops-build <需求号>` 启动执行会话。
- 执行会话是新会话；不带探索阶段的聊天历史。
- 没有 accepted/doing 卡、没有未完成执行项：不启动。

## 输入

- 需求卡：目标、非目标、约束、验收、未决、执行项。
- 卡声明的必读链接：design、spec、decision、manifest。
- 按需：当前 diff、测试结果、manifest、日志。
- 不默认读：历史聊天、探索阶段的错误推理。

- 需求卡就是交接对象；不新建 handoff 文件。
- 卡信息不足：停下，向 human 提具体问题；不回退到聊天猜。

## 步骤

1. 校验工作区：`git rev-parse --show-toplevel` 等于工作区根，`AGENTS.md` 存在。
2. 校验帽子：执行会话声明 `hat: dev`；不要求会话预设为 dev；帽子不对则停。
3. 校验卡：状态为 `accepted`/`doing`，至少一个未完成执行项；否则停。
4. 读卡与必读链接；列出未决问题；有阻塞项先问。
5. 只改卡声明的范围；先 manifest/design，再 payload；契约变更按 `AGENTS.d/agent/methods/change.md`。
6. 跑 `project/tooling/check/check.ps1`；失败按 `AGENTS.d/agent/methods/diagnosis.md` 定位。
7. 勾执行项（仅本卡 owner 范围）；需求状态由 lead 更新；不自行改需求范围。
8. 交付：命令、结果、diff、未覆盖项。

## 命令面

| 命令 | skill | 新会话 | 帽子 | 允许输入 | 说明 |
|---|---|---|---|---|---|
| `/ops-build <req>` | `ops-build` | 是 | dev | 需求号 | 从卡执行；不接受自由文本需求 |
| `/ops-review <req>` | `ops-review` | 是 | review | 需求号/commit | 只读评审，写报告 |
| `/ops-check` | `ops-check` | 否 | 任意 | 无 | 跑全量门禁，只报告 |
| `/ops-refresh` | `ops-refresh` | 否 | lead | 无 | 重生成需求清单 |
| `/ops-status` | `ops-status` | 否 | 任意 | 无 | 实时输出状态，不落文件 |
| `/ops-publish <version>` | `ops-publish` | 是 | release | 版本号 | 写发布说明、打 tag |
| `/ops-archive <path>` | `ops-archive` | 是 | lead | 路径 | 归档/替代，不删除 |
| `/ops-deliver <batch> --plan` | `ops-deliver` | 否 | 任意 | 批次号 | 只读输出波次、并行与串行原因 |
| `/req`、`/decision`、`/design`、`/spec` | — | 否 | lead/dev | 对话 | 产生意图/规范，不能无输入 |

### 门禁分档

| 档 | 命令 | 用途 |
|---|---|---|
| quick | `powershell -NoProfile -File project/tooling/check/check.ps1 -Quick`（Linux：`project/tooling/check/check.sh -q`；等价 `make quick`） | 只读评审、前置判定、改完自查；跳过 go 与前端，目标 < 15s |
| 全量 | `powershell -NoProfile -File project/tooling/check/check.ps1`（Linux：`project/tooling/check/check.sh`；等价 `make check`） | 提交前、交付前；含 `go test/build` 与 `npm build` |

- 两档的 validate、consistency、`git diff --check` 段输出一致，quick 只少 go 与前端两段。
- quick 绿不等于可交付：改动触及 `core/`、`core/shell/` 时，交付前必须跑全量。

- `/ops-publish`、`/ops-archive`、`/ops-review` 执行前先跑 `python project/tooling/check/preflight.py <子命令>`；退出码 0 通过、1 阻断、2 用法错误。
- 命令统一前缀 `ops-`；不新增同义命令。
- 命令只带标识，不携带需求正文；正文在卡里。
- 帽子由执行会话按步骤声明/切换，不要求 human 指派；命令只校验当前帽。
- 命令缺卡、卡状态不对、帽子不对：fail-closed。

## skill 工作区边界

- skill 文件只放在 `.agents/skills/ops-*/SKILL.md`，只被当前工作区发现，不安装到全局。
- skill 使用 `disable-model-invocation: true`、`user-invocable: true`；只出现在用户命令面。
- skill 检查 Git 根、`AGENTS.md`、卡路径；不依赖 `scope` 字段。
- 任一检查失败：停止，不读全局配置、不写工作区外。
- skill 只允许写 `project/`、`AGENTS.d/`、`outputs/` 中已登记路径。

## 停止条件

- 没有卡，或卡不是 accepted/doing。
- 没有未完成执行项，或执行项不在本会话 owner 下。
- 卡缺少约束/验收/未决信息，无法判断。
- 需要改卡外路径、加新需求、改 spec/design 契约。
- 工作区根不符，或 skill/命令不在本工作区。

## 与需求、设计、spec 的关系

- 需求卡是执行输入；design 是当前真相；spec 是必须遵守的契约。
- 执行会话不改需求意图；需要改意图：回 human，开新卡或改卡。
- 执行会话不改 spec；需要改契约：走变更流程，由 lead/human 确认。

## 证据

- 门禁命令与结果。
- diff 与未覆盖项。
- 执行项勾选与卡状态变化。
