<!--
status: active
owner: lead
updated: 2026-12-17
confirmed_by: human
-->
# AGENTS.md

本文件是 workspace 唯一入口：读本文件 → §3 路由 → 目标文档。任何 agent 在创建、修改、移动、删除文件前都必须先走这三步。

## 1. 效力与边界

- 优先级：human 明确指令 > 本文件 > `AGENTS.d/agent/<role>/rules.md` > `AGENTS.d/project/platform/**` > 局部说明。
- 冲突、缺信息、目标路径未登记：停止写入，报告 lead。
- 工作区根 = 本文件所在目录；所有相对路径以此为基准。
- 唯一 Git 根 = 工作区根；`.git` 只允许出现在根；禁止子仓库。
- 本文件是唯一入口；禁止新建 README、索引、第二入口。

## 2. 目录模型

根目录只允许：`AGENTS.md`、`.gitignore`、`.git/`、`.agents/`、`AGENTS.d/`、`project/`、`outputs/`。

### 2.1 团队文档 `AGENTS.d/`

```text
AGENTS.d/
├── agent/                     # 通用：怎么做
│   ├── lead|dev|review|release/rules.md
│   └── process/               # 需求、变更、诊断、文档、决策、设计、执行、Git
├── project/platform/          # 本项目：做过什么、为什么
│   ├── requirement/           # 需求卡 + 生成清单
│   ├── design/                # 跨需求设计（当前真相）
│   ├── spec/                  # 平台规范/契约：manifest、命名、任务、workflow、校验、AI、骨架
│   ├── decision.md            # 决策表：理由、落点、来源
│   └── release_<topic>.md
├── archive/                   # 以前是什么；status: archived
└── raw/                       # 外部原始附件；忽略，不入库
```

- `AGENTS.d` 是唯一允许带点的目录名。
- `agent/` 只放工作方式；`project/` 只放平台事实；两者不互相复制。
- `archive/` 只读；`raw/` 不入库、不作为规则来源。
- `raw/` 是 L3 证据：冷存储，不默认读；需要时按引用检索。
- 子目录按用途分；文件名不用编号前缀。
- `outputs/` 只放过程产物：`output_agent/<role>/`、`output_project/`；不入库、不作权威来源。
- 决策、设计的格式与生命周期：`process/decision.md`、`process/design.md`。
- `project/platform/spec/` 是平台规范/契约；`design/` 是当前真相；`agent/process/` 是 agent 方法。

### 2.2 平台代码 `project/platform/`

```text
project/platform/
├── 00_manifest.json
├── core/        runtime api store registry ai shell config plugin
├── module/      server network os service cluster cloud
├── flow/        server k8s cloud
├── extension/
├── tooling/     validator check scaffold
├── conf/ data/ bin/
```

- 命名空间目录不是实体，不放 manifest、不放实现。
- 只有实体、工作流、扩展、支撑节点有 `00_manifest.json`；维度由父 manifest 的 `dimensions` 声明。
- 平台根就是树根；`tree` 是抽象，不建目录。

### 2.3 命名

- `/` 是唯一层级分隔符；实体名与 feature 名单 token，禁止 `-`、`_`、`.`。
- 全局 ID = 路径点号；feature ID = `<entity-id>.<feature>`；跨实体引用只用全 ID。
- 概念只写 `entity.domain/type/tags`，不建资源实例目录。
- 完整规则与反例：`AGENTS.d/project/platform/spec/naming.md`。

### 2.4 项目本地命令

- 只放 `.agents/skills/ops-<verb>/SKILL.md`；只被当前工作区发现，不安装到全局。
- 命令统一前缀 `ops-`；skill 只做执行绑定，规则引用 `AGENTS.d/agent/process/`。
- skill 使用 `disable-model-invocation: true`、`user-invocable: true`，只出现在用户命令面。
- 不建第二入口；`AGENTS.md` 仍是唯一入口。

## 3. 路由

路由只有三张表：任务找文档、任务定角色、角色定写范围。新路径先登记到 §3.3，再创建。

### 3.1 任务 → 文档

| 任务 | 必读 |
|---|---|
| 角色权限、交接、写范围 | `AGENTS.d/agent/<role>/rules.md` |
| 新需求分类与方案判定 | `AGENTS.d/agent/process/requirement.md` |
| 变更、迁移、兼容、回滚 | `AGENTS.d/agent/process/change.md` |
| 故障诊断、根因、回归 | `AGENTS.d/agent/process/diagnosis.md` |
| 文档状态机、文件头、归档、写作 | `AGENTS.d/agent/process/document.md` |
| 决策格式、状态、落点 | `AGENTS.d/agent/process/decision.md` |
| 设计生命周期、scope | `AGENTS.d/agent/process/design.md` |
| 从需求卡执行开发、命令与 skill 边界 | `AGENTS.d/agent/process/execution.md` |
| 项目本地命令 | `.agents/skills/ops-*/SKILL.md` |
| Git 提交与跟踪范围 | `AGENTS.d/agent/process/git.md` |
| manifest 字段、维度 | `AGENTS.d/project/platform/spec/manifest.md` |
| 命名与反例 | `AGENTS.d/project/platform/spec/naming.md` |
| 任务与进度模型 | `AGENTS.d/project/platform/spec/task.md` |
| workflow 设计 | `AGENTS.d/project/platform/spec/workflow.md` |
| 校验器与 CI | `AGENTS.d/project/platform/spec/validation.md` |
| AI 只读边界 | `AGENTS.d/project/platform/spec/ai.md` |
| 新建实体/文档骨架 | `AGENTS.d/project/platform/spec/scaffold.md` |
| 已决策项、决策落点 | `AGENTS.d/project/platform/decision.md` |
| 需求清单与需求状态 | `AGENTS.d/project/platform/requirement/index.md` |
| 执行项与进度 | `AGENTS.d/project/platform/requirement/NNN_*.md` 的 `## 执行项` |
| 领域设计（跨需求真相） | `AGENTS.d/project/platform/design/` |
| 规则演变历史 | `AGENTS.d/archive/rule_history.md`；仅追溯 |
| 历史架构基线 | `AGENTS.d/archive/v4_landing_plan.md`；仅追溯 |

### 3.2 任务 → 角色

- 角色 = 会话的 agent 名称/预设；本工作区只有 `lead`、`dev`、`review`、`release`。
- 会话不会因任务内容自动切换角色；一个会话同一时间只有一个角色。
- 未声明角色、或角色不在下表：只读，不得写（fail-closed），先由 human 指定。
- 需要另一角色：新建对应预设的会话；或由 human 明确指派，并在任务开始时声明“以 X 角色执行”。

| 任务形态 | 角色 |
|---|---|
| 改 `AGENTS.md`、规则、流程、路径登记、索引 | lead |
| 建/改 `project/` 代码、manifest、测试 | dev |
| 只读评审、出 blocker 报告 | review |
| 冻结、打 tag、写发布说明 | release |
| 裁决边界、删历史、强推 | human |

### 3.3 角色 → 写范围

| 角色 | 必读细则 | 可写 |
|---|---|---|
| lead | `AGENTS.d/agent/lead/rules.md` | `AGENTS.md`、`.gitignore`、`.agents/`、`AGENTS.d/agent/`、`AGENTS.d/project/platform/{requirement,design,spec}/`、`AGENTS.d/project/platform/decision.md`、`AGENTS.d/archive/`、`outputs/output_agent/lead/` |
| dev | `AGENTS.d/agent/dev/rules.md` | `project/`、`AGENTS.d/project/platform/design/`、`AGENTS.d/project/platform/requirement/NNN_*.md` 的 `## 执行项`、`outputs/output_project/`、`outputs/output_agent/dev/` |
| review | `AGENTS.d/agent/review/rules.md` | 仅 `outputs/output_agent/review/`；其余只读 |
| release | `AGENTS.d/agent/release/rules.md` | `AGENTS.d/project/platform/release_<topic>.md`、`outputs/output_agent/release/`；`project/` 只读 |

- 无对应细则或细则未加载：不得写。
- 一个路径同一时间只允许一个写 owner；设计文件的 owner 以文件头 `owner` 为准。
- `requirement/NNN_*.md` 是唯一需求来源；`requirement/index.md` 由脚本生成，禁止手改。
- dev 只在自己名下需求的 `## 执行项` 勾选或改状态；需求状态与新增需求仅 lead 写。
- lead 维护模型、ID/命名、路径登记、流程与最终一致性；不代替 review 出技术结论。
- dev 按实体/feature/维度实现，manifest-first；feature 代码不进 core。
- review 只读，只写评审报告；release 只做冻结/发布，不改代码。

## 4. 工作流

1. 接单：读本文件 → §3 路由 → 目标 manifest/文档；确认 Git 根、分支、工作区。
2. 立契：新需求按 `process/requirement.md` 的规则写卡；缺项停止。
3. 设计：先改 manifest 或 design，再改 payload；契约或结构变更按 `process/change.md`。
4. 实现：从 accepted/doing 需求卡进入新执行会话；feature 代码只在所属实体维度内；core 只加通用能力；同次更新 manifest 与文档。
5. 验证：`cd project/platform && make check`；失败按 `process/diagnosis.md` 定位，不得先改代码。
6. 评审：review 按 `process/requirement|change|diagnosis.md` 检查分类、影响面、证据；blocker 未关闭不交付。
7. 提交：只 add 本任务路径；提交信息见 `process/git.md`。
8. 交付：给出命令、结果摘要、diff；需要发布走 `AGENTS.d/agent/release/rules.md`。

### 4.1 需求与执行项

- 唯一来源：`AGENTS.d/project/platform/requirement/<NNN>_<topic>.md`；卡头 front matter 是状态与标签的唯一位置。
- `requirement/index.md` 是生成视图：`make index` 重生成，`make check` 校验新鲜度；禁止手改。
- 讨论结论必须转成需求卡；agent 只能起草 `proposed`，不得自行确认 `accepted`。
- 需求卡必须让未参与讨论的新会话判断：做什么、不做什么、为什么、约束、验收、未决；不规定章节和条数。
- 卡必须声明执行会话的必读/按需/不读范围；卡外信息不作为执行依据。
- 开发只从 `accepted`/`doing` 且至少有一个未完成执行项的卡开始，不从聊天直接改代码；入口是 `/ops-build <req>`。
- 执行项写在卡内 `## 执行项`：`- [ ] 标题 | owner=… | 状态=open|doing|blocked | 验收=…`。
- 需求状态：`proposed | accepted | doing | done | dropped`；需求 `done` = 全部执行项勾选且验收通过。
- 详见 `AGENTS.d/agent/process/requirement.md`。

### 4.2 决策与设计

- 跨需求、难回滚、会被再次问到的决策写 `AGENTS.d/project/platform/decision.md`；局部取舍写卡内 `## 决策`。
- 决策必须有日期、来源需求、落点；`pending` 挂执行项，`landed` 落点存在，`withdrawn` 备注原因。
- 设计是当前真相：跨需求放 `design/`，单需求内联在卡 `## 设计`；同一 scope 只有一份 `active`；换方案新建并写 `superseded_by`。
- 详见 `AGENTS.d/agent/process/decision.md`、`AGENTS.d/agent/process/design.md`。

## 5. 红线

- 越权写入、未登记路径、密钥泄漏、状态违规、历史破坏：停止，保留现场，报告 lead/human；不自行删证据或回滚他人改动。
- 只 `git add <精确路径>`；禁止 `git add -A`、`git add .`。
- 未经 human 确认不执行 `push --force`、`reset --hard`、`clean -fd` 或改写公共历史；推送失败不得声称已推送。
- 废弃规则只归档不删除；改路径必须同次全局替换并搜索验证。
- 不新建 README、第二入口、子仓库；不把 `outputs/` 当源码或权威来源。

## 6. AI 读写

- 任务开始只读最小集：本文件 → §3 路由 → 目标文档；禁止全仓扫描。
- 变更只改必要文件；不边做边重构无关内容；证据 = 命令 + 结果摘要 + diff；禁止“应该可以”。
- 聊天是证据，工件是上下文；执行会话不默认读聊天，缺信息就停下问。
- 规则密度、写作格式、门禁脚本化：见 `AGENTS.d/agent/process/document.md`。
