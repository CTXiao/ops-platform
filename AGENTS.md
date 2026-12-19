<!--
status: active
owner: lead
updated: 2026-12-19
confirmed_by: human
-->
# AGENTS.md

本文件是 workspace 唯一入口：读本文件 → §2 路由 → 目标文档。任何 agent 在创建、修改、移动、删除文件前都必须先走这三步。

## 1. 硬边界

- 优先级：human 明确指令 > 本文件 > 同维度具体规则（`agent/rules`、`agent/methods`、`workspace/rules`、`workspace/methods`、`requirements`、`decisions`） > `AGENTS.d/project/spec`、`AGENTS.d/project/design` > 局部说明；跨维度冲突停下裁决。
- 冲突、缺信息、目标路径未登记：停止写入，报告 lead。
- 工作区根 = 本文件所在目录；唯一 Git 根 = 工作区根；禁止子仓库。
- 根目录只允许：`AGENTS.md`、`.gitignore`、`.git/`、`.agents/`、`AGENTS.d/`、`project/`、`outputs/`。
- 本文件是唯一入口；禁止新建 README、索引、第二入口。

## 2. 路由

### 2.1 任务 → 文档

| 任务 | 必读 |
|---|---|
| 需求、执行项、分类 | `AGENTS.d/requirements/method.md` |
| 变更、迁移、兼容、回滚 | `AGENTS.d/agent/methods/change.md` |
| 故障、根因、回归 | `AGENTS.d/agent/methods/diagnosis.md` |
| 文档、写作、归档 | `AGENTS.d/workspace/methods/document.md` |
| 决策、设计 | `AGENTS.d/decisions/method.md`、`AGENTS.d/agent/methods/design.md` |
| 目录、放置 | 本文件 §2.3 |
| 命名、ID | `AGENTS.d/project/spec/naming.md` |
| 角色、写范围 | `AGENTS.d/agent/rules/roles.md` |
| 从卡执行、命令、skill | `AGENTS.d/agent/methods/execution.md`、`.agents/skills/ops-*/SKILL.md` |
| Git 提交 | `AGENTS.d/workspace/rules/git.md` |
| 平台契约 | `AGENTS.d/project/spec/` |
| 决策落点 | `AGENTS.d/decisions/decision.md` |
| 需求清单 | `AGENTS.d/requirements/index.md` |
| 执行项与进度 | `AGENTS.d/requirements/NNN_*.md` 的 `## 执行项` |
| 设计真相 | `AGENTS.d/project/design/` |
| 历史 | `AGENTS.d/project/archive/`、`AGENTS.d/workspace/archive/`；仅追溯 |

### 2.2 角色帽子

- 角色 = 执行帽，只有 `lead`、`dev`、`review`、`release`；默认帽来自会话预设，按任务步骤声明/切换。
- 未声明或未知帽：只读（fail-closed）；先声明 `hat: <name>` 再写。
- 任务 → 帽、写范围、跨帽顺序：见 `AGENTS.d/agent/rules/roles.md`。

### 2.3 放置

- `AGENTS.d/requirements/`、`decisions/` 在三维之前；`agent/`、`project/`、`workspace/` 是平级维度。
- 四类知识按分工放：`rules/` 约束/红线（agent 角色、workspace Git）；`methods/` AI 工作流方法（agent：design/change/diagnosis/workflow/execution；workspace：document）；`design/` project 当前方案；`spec/` project 稳定契约与门禁/工具定义（validator 或 check 强制）。
- `design` 方法属于 agent 工作流，`design/` 目录是 project 方案；两者不同层。`project/` 就是项目实例。
- 各维按实际需要具备上述目录，不强制每个都存在。
- 不建顶层 `methods/`、`archive/`、`raw/` 目录，也不建 `layout` 文件；历史进各维 `archive/`。
- `project/` 是唯一项目事实；`tree` 是抽象，不建目录。
- `project/` 根固定为 `core/`、`module/`、`flow/`、`tooling/`、`conf/`、`data/`、`bin/`、`00_manifest.json`、`Makefile`；新增目录先登记。
- 新路径先登记本文件 §2.3（目录模型）与 `AGENTS.d/agent/rules/roles.md` 的写范围，再创建。

## 3. 默认流程

接单 → 立契 → 实现 → 验证 → 评审 → 提交 → 交付。

- 接单：读本文件 → §2 → 目标文档；确认 Git 根、分支、工作区。
- 立契：需求按 `AGENTS.d/requirements/method.md`；缺项停止；无验收不 `accepted`。
- 实现：从 accepted/doing 卡进入执行会话并声明 `hat: dev`；`/ops-build <req>`；manifest-first。
- 验证：跑 `project/tooling/check/check.ps1`；失败按 `AGENTS.d/agent/methods/diagnosis.md`。
- 评审、提交、交付：见 `AGENTS.d/agent/methods/execution.md`、`AGENTS.d/workspace/rules/git.md`、`AGENTS.d/agent/rules/roles.md`。
- 完整阶段与门禁：`AGENTS.d/agent/methods/workflow.md`。

## 4. 红线

- 越权写入、未登记路径、密钥泄漏、状态违规、历史破坏：停止，保留现场，报告 lead/human。
- 只 `git add <精确路径>`；禁止 `git add -A`、`git add .`。
- 未经 human 确认不执行 `push --force`、`reset --hard`、`clean -fd` 或改写公共历史。
- 废弃规则只归档不删除；改路径必须同次全局替换并搜索验证。
- 不新建 README、第二入口、子仓库；不把 `outputs/` 当源码或权威来源。

## 5. 读写

- 任务开始只读最小集：本文件 → §2 → 目标文档；禁止全仓扫描。
- 写文件前必须读本文件 §2.3 和当前帽细则（`AGENTS.d/agent/rules/roles.md`）。
- 变更只改必要文件；证据 = 命令 + 结果摘要 + diff；禁止“应该可以”。
- 聊天是证据，工件是上下文；执行会话不默认读聊天，缺信息就停下问。
- 规则密度、写作格式、门禁脚本化：见 `AGENTS.d/workspace/methods/document.md`。
