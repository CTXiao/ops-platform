<!--
status: active
owner: lead
updated: 2026-12-16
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

根目录只允许：`AGENTS.md`、`.gitignore`、`.git/`、`AGENTS.d/`、`project/`、`outputs/`。

### 2.1 团队文档 `AGENTS.d/`

```text
AGENTS.d/
├── agent/                     # 怎么做
│   ├── lead|dev|review|release/rules.md
│   └── process/requirement.md|change.md|diagnosis.md|document.md|git.md
├── project/platform/          # 做什么：与代码目录对齐
│   ├── decision/landing.md
│   ├── spec/task.md|manifest.md|naming.md|workflow.md|validation.md|ai.md|scaffold.md
│   ├── requirement/<NNN>_<topic>.md|index.md
│   ├── status/compliance.md
│   ├── domain/server_acceptance.md
│   └── history/rule_history.md|release_<topic>.md
├── archive/                   # 以前是什么；status: archived
└── raw/                       # 外部原始附件；忽略，不入库
```

- `AGENTS.d` 是唯一允许带点的目录名。
- `agent/` 只放工作方式；`project/` 只放平台事实；两者不互相复制。
- `archive/` 只读；`raw/` 不入库、不作为规则来源。
- 子目录按用途分；文件名不用编号前缀。
- `outputs/` 只放过程产物：`output_agent/<role>/`、`output_project/`；不入库、不作权威来源。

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
- 只有叶子实体和维度目录有 `00_manifest.json`。
- 平台根就是树根；`tree` 是抽象，不建目录。

### 2.3 命名

- `/` 是唯一层级分隔符；实体名与 feature 名单 token，禁止 `-`、`_`、`.`。
- 全局 ID = 路径点号；feature ID = `<entity-id>.<feature>`；跨实体引用只用全 ID。
- 概念只写 `entity.domain/type/tags`，不建资源实例目录。
- 完整规则与反例：`AGENTS.d/project/platform/spec/naming.md`。

## 3. 路由

路由只有三张表：任务找文档、任务定角色、角色定写范围。新路径先登记到 §3.3，再创建。

### 3.1 任务 → 文档

| 任务 | 必读 |
|---|---|
| 角色权限、交接、写范围 | `AGENTS.d/agent/<role>/rules.md` |
| 新需求分类与方案判定 | `AGENTS.d/agent/process/requirement.md` |
| 变更、迁移、兼容、回滚 | `AGENTS.d/agent/process/change.md` |
| 故障诊断、根因、回归 | `AGENTS.d/agent/process/diagnosis.md` |
| 文档状态机、文件头、归档 | `AGENTS.d/agent/process/document.md` |
| Git 提交与跟踪范围 | `AGENTS.d/agent/process/git.md` |
| manifest 字段、维度 | `AGENTS.d/project/platform/spec/manifest.md` |
| 命名与反例 | `AGENTS.d/project/platform/spec/naming.md` |
| 任务与进度模型 | `AGENTS.d/project/platform/spec/task.md` |
| workflow 设计 | `AGENTS.d/project/platform/spec/workflow.md` |
| 校验器与 CI | `AGENTS.d/project/platform/spec/validation.md` |
| AI 只读边界 | `AGENTS.d/project/platform/spec/ai.md` |
| 新建实体/文档骨架 | `AGENTS.d/project/platform/spec/scaffold.md` |
| 已决策项 | `AGENTS.d/project/platform/decision/landing.md` |
| 需求状态与缺口 | `AGENTS.d/project/platform/status/compliance.md` |
| 需求清单与需求状态 | `AGENTS.d/project/platform/requirement/index.md` |
| 执行项与进度 | `AGENTS.d/project/platform/requirement/NNN_*.md` 的 `## 执行项` |
| 服务器接维等领域设计 | `AGENTS.d/project/platform/domain/server_acceptance.md` |
| 规则历史、发布说明 | `AGENTS.d/project/platform/history/` |
| 历史架构基线 | `AGENTS.d/archive/v4_landing_plan.md`；仅追溯时读 |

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
| lead | `AGENTS.d/agent/lead/rules.md` | `AGENTS.md`、`.gitignore`、`AGENTS.d/agent/`、`AGENTS.d/project/platform/{requirement,decision,spec,status,history}/`、`AGENTS.d/archive/`、`outputs/output_agent/lead/` |
| dev | `AGENTS.d/agent/dev/rules.md` | `project/`、`AGENTS.d/project/platform/domain/`、`AGENTS.d/project/platform/requirement/NNN_*.md` 的 `## 执行项`、`outputs/output_project/`、`outputs/output_agent/dev/` |
| review | `AGENTS.d/agent/review/rules.md` | 仅 `outputs/output_agent/review/`；其余只读 |
| release | `AGENTS.d/agent/release/rules.md` | `AGENTS.d/project/platform/history/release_<topic>.md`、`outputs/output_agent/release/`；`project/` 只读 |

- 无对应细则或细则未加载：不得写。
- 一个路径同一时间只允许一个写 owner。
- `requirement/NNN_*.md` 是唯一需求来源；`requirement/index.md` 由脚本生成，禁止手改。
- dev 只在自己名下需求的 `## 执行项` 勾选或改状态；需求状态与新增需求仅 lead 写。
- lead 维护模型、ID/命名、路径登记、流程与最终一致性；不代替 review 出技术结论。
- dev 按实体/feature/维度实现，manifest-first；feature 代码不进 core。
- review 只读，只写评审报告；release 只做冻结/发布，不改代码。

## 4. 工作流

### 4.1 阶段

1. 接单：读本文件 → §3 路由 → 目标 manifest/文档；确认 Git 根、分支、工作区。
2. 立契：新需求按 `process/requirement.md` 完成 5 元组、四分类、第二来源检查；缺项停止。
3. 设计：先改 `00_manifest.json`，再改 payload；契约或结构变更按 `process/change.md`。
4. 实现：feature 代码只在所属实体维度内；core 只加通用能力；同次更新 manifest 与文档。
5. 验证：跑 §4.2 全部命令；失败按 `process/diagnosis.md` 定位，不得先改代码。
6. 评审：review 按 `process/requirement|change|diagnosis.md` 检查分类、影响面、证据；blocker 未关闭不交付。
7. 提交：只 add 本任务路径；提交信息见 `process/git.md`。
8. 交付：给出命令、结果摘要、diff；需要发布走 `AGENTS.d/agent/release/rules.md`。

### 4.2 验证命令

```bash
cd project/platform && make check

python project/platform/tooling/validator/validate.py --root project/platform
cd project/platform/core && go test ./... && go build -o ../bin/ops-platform ./cmd/ops-platform
cd project/platform/core/shell && npm run build
```

- Windows 一键：`project/platform/tooling/check/check.ps1`。
- API/前端改动追加冒烟：`/healthz`、任务创建/查询、静态页 200。
- 实体/feature/维度变更追加：`00_manifest.json` 存在、feature ID 唯一、维度引用可解析。
- 文档变更追加：无悬空链接、无旧路径引用。

### 4.3 自检清单

- [ ] 路径已登记；owner 与访问条件匹配；无未登记目录或文件。
- [ ] 命名合规；无空格、中文、大写、状态词、临时词。
- [ ] 文档头完整；`source`/`superseded_by` 一致；`draft` 未被引用。
- [ ] 内容单一用途；引用的路径存在。
- [ ] 无密钥、真实凭据、大文件、生成物、临时文件。
- [ ] `git status --short` 仅本任务文件；`git diff --check` 通过；diff 已读。

### 4.4 需求与执行项

- 需求唯一来源：`AGENTS.d/project/platform/requirement/<NNN>_<topic>.md`；卡头 front matter 是状态与标签的唯一位置。
- `requirement/index.md` 是生成视图：`make index` 重生成，`make check` 校验新鲜度；禁止手改。
- 讨论结论必须转成需求卡；agent 只能起草 `proposed`，不得自行确认 `accepted`。
- 执行项写在卡内 `## 执行项`：`- [ ] 标题 | owner=… | 状态=open|doing|blocked | 验收=…`。
- 需求状态：`proposed | accepted | doing | done | dropped`；执行项状态：`open | doing | blocked`。
- 需求 `done` = 全部执行项勾选且验收通过；已决策只写 `decision/landing.md`；能力状态只写 `compliance.md`。

## 5. 红线

- 越权写入、未登记路径、密钥泄漏、状态违规、历史破坏：停止，保留现场，报告 lead/human；不自行删证据或回滚他人改动。
- 只 `git add <精确路径>`；禁止 `git add -A`、`git add .`。
- 未经 human 确认不执行 `push --force`、`reset --hard`、`clean -fd` 或改写公共历史；推送失败不得声称已推送。
- 废弃规则只归档不删除；改路径必须同次全局替换并搜索验证。

## 6. AI 读写效率

- 一行一条规则；只写可执行约束，不写背景、形容词、口号。
- 全局规则只写一次；角色细节只写角色细则，其余用路径引用。
- 表格只做映射；列表只做规则；代码块只放命令与模板。
- 每条门禁必须有命令或检查项；无检查项的规则删除。
- 文档首屏给结论或当前状态；细节后置。
- 任务开始只读最小集：本文件 → §3 路由 → 目标文档；禁止全仓扫描。
- 变更只改必要文件；不边做边重构无关内容。
- 多值字段用数组；单值才用 scalar；禁止逗号分隔字符串。
- 稳定高频检查必须脚本化：默认跑 `make check` 或 `tooling/check/check.ps1`，LLM 只解释失败。
- 校验规则变更时同次更新 `tooling/validator` 与 `tooling/check`；规则与脚本不得漂移。
- 证据 = 命令 + 结果摘要 + diff；禁止“应该可以”。
- 新规则先 `draft`；human 确认后 `active`；旧规则 `archived`。
