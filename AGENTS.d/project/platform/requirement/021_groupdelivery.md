<!--
status: accepted
owner: dev
batch: B06
labels: process, group
priority: p1
updated: 2026-12-18
depends: 017,018,019,020
scope: AGENTS.d/agent/process/requirement.md, AGENTS.d/agent/process/execution.md, project/platform/tooling/check/consistency.py, project/platform/tooling/check/status.py, project/platform/tooling/check/commands.yaml, Makefile, .agents/skills/ops-deliver/SKILL.md
source: human 2026-12-18：由立契会话记录组内依赖，分组作为交付与并发单位；落实
design: —
decisions: D0013
-->

# 需求分组交付（batch 语义与批次计划）

## 问题

- `batch` 目前只是标签：无格式校验、无 legacy 概念、无组状态。B03 跨 3 天 6 张卡（12-16/17/18）、B04 跨 12-15/16，说明历史 batch 是“交付波次”，不是“一次对话产出”。
- 组内先后靠正文散文（“在 017 合入后启动”），无法自动排序；谁和谁能并行也没有边界。
- 没有“同时只落一组”的约束：B02、B04、B06 三组 ready 并存，多组同时推进时改动互相踩。
- 本卡把 batch 升级为交付分组，并在立契时由生成会话写死 `depends:`/`scope:`（字段定义见 018），组顺序与并发因此可机读。

## 目标

- **分组语义**：`B00–B05` 为历史交付批次（legacy，闭组、不再收新卡，允许既有 doing 卡收尾）；`B06` 起为“一次定稿的会话分组”。
- **组状态派生**：`planning`（全 proposed）/ `ready`（有 accepted、无 doing）/ `landing`（有 doing）/ `landed`（全 done/dropped）。
- **唯一 landing**：同时最多 1 个受约束组（`B06` 及以后）处于 landing；ready 组只排队，不得启动执行；新组进 landing 前前组必须 landed 或显式 on-hold。
- **组内顺序**：拓扑排序 `depends`；可并行 = 无依赖且 `scope` 不相交；热点文件（`index.md`、`Makefile`、`execution.md`、`requirement.md`、`check.ps1`）默认串行。
- **分组视图**：`index.md` 生成「## 分组」段：组 → 卡、状态、legacy 标记、下一张可执行卡。
- **批次计划命令**：`/ops-deliver <batch> --plan` 只读输出波次、并行组、冲突、每卡命令与验收点。

## 范围

- 包含：`AGENTS.d/agent/process/requirement.md`（分组规则）、`consistency.py`（校验 + 分组视图）、`status.py`（`--group`）、`/ops-deliver` 的 SKILL 与 `execution.md` 命令面、`commands.yaml`、`Makefile`。
- 不含：自动 spawn 子会话、自动提交、跨组依赖（视为错误）、legacy 组回填新卡、改需求状态枚举。

## 约束

- 017/018/019 先落地：需要 `status.py`、`depends/scope` 字段与校验；本卡 `depends: 017,018,019,020`。
- legacy 判定只依赖 batch 编号区间（`B00–B05`），不新建注册表文件、不加第二入口；分组视图只写进生成的 `index.md`。
- 跨组 `depends` 直接报错，不猜测；确需跨组时由 human 裁决后另立决策。
- 组视图与 landing 判定不得手改；`index.md` 仍是生成物。
- 不新增命令前缀；`/ops-deliver` 必须登记 `execution.md` 命令面与 skill 目录。

## 验收

1. `consistency.py` 校验：`batch` 匹配 `B\d{2}`；`depends` 指向存在卡且同 batch；DAG 无环；`scope` 非空；受约束组 landing 数 > 1 时非 0；跨组 depends 非 0。
2. `make index` 后 `index.md` 含「## 分组」段：B06 列出 017–021、各自状态与下一张可执行卡；B00–B05 标 legacy。
3. `python project/platform/tooling/check/status.py --group B06` 输出组状态与可执行/阻塞卡；`/ops-deliver B06 --plan` 输出波次 `[017,018] → 019 → 020 → 021`，且 020 标出与 019 共享 `execution.md` 的串行原因。
4. 人为把 021 的 `depends` 改成 `016`（跨组）或制造环，`consistency.py` 非 0 并按文件报错。
5. `check.ps1` 全绿；`/ops-deliver` 在 `execution.md` 命令面与 skill 目录可见。

## 未决

- 自动 spawn 是否做：受 DSH 子代理继承父预设、无 worktree 隔离限制，本卡只做 `--plan`；自动执行另立卡，并需 human 授权 dev 角色委派。
- legacy 组如何关账：B03 收尾后由 lead 标 `landed`（历史），本卡不强制、不回溯改动。
- 组内并行是否值得：B06 实测波次为 2+1+1+1，并行收益有限；阈值（≥5 卡且 ≥2 条无交集支线）写进规则，达阈值才启用并行建议。

## 必读

- `AGENTS.d/agent/process/requirement.md`（批次与执行项规则）、`AGENTS.d/agent/process/execution.md`（命令面）。
- `project/platform/tooling/check/consistency.py`、`project/platform/tooling/check/status.py`（017 产物）。

## 按需

- `.agents/skills/ops-status/SKILL.md`（新命令写法参考）、`AGENTS.d/agent/process/workspace.md`（路径登记）。
- `AGENTS.d/project/platform/requirement/index.md`（生成物，不手改）。

## 不读

- `AGENTS.d/raw/`、历史聊天。

## 执行项

- [ ] 分组规则写入 `requirement.md` | owner=lead | 状态=open | 验收=含 batch 语义、legacy 区间、组状态、唯一 landing、跨组禁止与示例
- [ ] `consistency.py` 分组校验与 `index.md` 分组视图 | owner=dev | 状态=open | 验收=违例逐条非 0，视图随卡生成
- [ ] `status.py --group` 与 `/ops-deliver --plan` | owner=dev | 状态=open | 验收=B06 输出波次 [017,018]→019→020→021 并标出串行原因
- [ ] 命令登记与 skill | owner=lead | 状态=open | 验收=`execution.md` 命令面 + `.agents/skills/ops-deliver/SKILL.md` 同时存在
