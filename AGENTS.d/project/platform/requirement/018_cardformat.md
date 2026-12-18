<!--
status: accepted
owner: lead
batch: B06
labels: process, format
priority: p1
updated: 2026-12-18
depends: —
scope: AGENTS.d/agent/process/requirement.md, AGENTS.d/project/platform/requirement/00[0-9]_*.md, AGENTS.d/project/platform/requirement/01[0-6]_*.md, project/platform/tooling/scaffold/template/requirement.md
source: human 2026-12-18：P1 整理；blocked 原因与 updated 无法机读（017 分析）
design: —
decisions: —
-->
# 需求卡字段可机读增强

## 问题

- 执行项缺 `阻塞=`/`解除=` 字段：`状态=blocked` 的 2 条（013 的“插件与内置统一模型”“离线单目录部署”）只能把原因写在缩进的「证据」行里，格式自由，脚本无法统计阻塞依赖。
- 卡头缺 `updated`：模板 [requirement.md](</D:/ai_workspace/dsh_workspace/ops-platform/project/platform/tooling/scaffold/template/requirement.md>) 已带 `updated`，但 000–016 的 17 张存量卡未填（017–020 由脚手架生成时已带）；design/decision 有该字段。缺它就算不出停滞天数、无法做超期提示。
- 卡头缺 `depends:`/`scope:`：组内先后只写在正文散文（“在 017 合入后启动”），无法算顺序与并行；写域也只有自然语言，无法判冲突。
- 两项都不影响现有门禁（`consistency.py` 不校验），所以缺口不会被发现。

## 目标

- `AGENTS.d/agent/process/requirement.md`：执行项格式增补 `阻塞=`（`状态=blocked` 时必填）与 `解除=`（可选，写依赖需求号）；卡头 `updated` 定为必填。
- 迁移存量：000–016 补 `updated`；017–020 与 021 补 `depends`/`scope`；013 两条 blocked 把「证据」行里的依赖提炼成 `阻塞=009`、`阻塞=011` 并补 `解除=`。
- 卡头增补 `depends:`（组内卡号列表）与 `scope:`（写域 glob），由立契会话在源头写死；语义与状态机见 `021`。
- 与 019 配对：本卡只补字段与规则，校验由 019 实现；顺序必须先本卡后 019。

## 范围

- 包含：`AGENTS.d/agent/process/requirement.md`、`requirement/000–016` 卡头（`updated`）、`requirement/017–021` 卡头（`depends`/`scope`）、013 的两条执行项、`tooling/scaffold/template/requirement.md`。
- 不含：`consistency.py` 校验实现（019）、分组状态机与计划命令（021）、索引生成逻辑、设计文件、决策表、执行项标题与验收内容。

## 约束

- 只补字段，不改需求意图、标题、验收、状态；013 仍是 `doing`、3/12。
- `阻塞=` 写“依赖需求号 + 缺什么”，单行；`解除=` 只写 3 位需求号或 `—`。
- 与 019 有先后：迁移完成前开 019 会全红；本卡完成后再由 019 收紧校验。
- `updated` 语义：任何改卡动作（含勾执行项）都更新为当天，不写未来日期。

## 验收

1. 18 张卡（000–017）卡头均有 `updated: 2026-12-18`；`consistency.py` 绿。
2. `requirement.md` 的「拆执行项」段含 `阻塞=`/`解除=` 定义、blocked 必填说明与一条示例；卡头段写明 `updated` 必填。
3. 013 两条 blocked 行含 `阻塞=009`、`阻塞=011` 与 `解除=`，内容与现有证据行一致（不自创依赖关系）。
4. `make index` 后索引内容无行变更（`updated`/`depends`/`scope` 不进清单）；`git diff` 只出现 frontmatter 与那两行。
5. 017–021 卡头的 `depends`/`scope` 与 B06 计划一致：017/018 无依赖，019 依赖 017,018，020 依赖 017,019，021 依赖 017–020；新 scaffold 生成的卡带 `depends: —`、`scope: —`。

## 未决

- `阻塞=` 是否允许自由文本补充：建议字段只写需求号，说明留在证据行；若执行会话需要一句话原因，可加 `阻塞说明=`，本卡不预置。
- `updated` 是否要求 019 做“超期告警”：建议先只校验格式与必填，告警另议，避免噪声。

## 必读

- `AGENTS.d/agent/process/requirement.md`（执行项与卡头规则）。
- `project/platform/tooling/check/consistency.py` 的 `HEADER`、`TASK` 正则（确认字段名不会破坏现有解析）。

## 按需

- `AGENTS.d/project/platform/requirement/013_v4compliance.md`（唯一带 blocked 的卡）。
- `AGENTS.d/project/platform/requirement/index.md`（确认迁移后清单不变）。

## 不读

- `AGENTS.d/raw/`、历史聊天。

## 执行项

- [ ] `requirement.md` 规则增补 `阻塞=`/`解除=`、`updated`、`depends`/`scope` | owner=lead | 状态=open | 验收=规则段含定义、blocked 必填说明与示例
- [ ] 000–016 补 `updated` | owner=lead | 状态=open | 验收=17 张全部有值，consistency 绿
- [x] 017–021 补 `depends`/`scope` | owner=lead | 状态=done | 验收=5 张字段齐全且与 B06 计划一致
- [ ] 013 两条 blocked 迁移到 `阻塞=`/`解除=` | owner=lead | 状态=open | 验收=字段齐全且与证据行一致
- [ ] 脚手架模板带 `depends`/`scope` | owner=dev | 状态=open | 验收=新生成卡自动带两字段（`—` 占位）