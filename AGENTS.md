<!--
status: active
owner: lead
updated: 2026-12-16
confirmed_by: human
-->
# AGENTS.md

本文件是 workspace 唯一入口。任何 agent 在创建、修改、移动、删除文件前，必须先读本文件，再按 §3 路由读对应细则。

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
│   └── process/requirement.md|change.md|diagnosis.md
├── project/platform/          # 做什么：与代码目录对齐
│   ├── decision/landing.md
│   ├── spec/task.md|manifest.md|workflow.md|validation.md|ai.md
│   ├── status/compliance.md|backlog.md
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
- 新增路径必须先在本文件 §2 或 §4 登记，再创建。

### 2.2 平台代码 `project/platform/`

```text
project/platform/
├── 00_manifest.json
├── core/        runtime api store registry ai shell config plugin
├── module/      server network os service cluster cloud
├── flow/        server k8s cloud
├── extension/
├── tooling/     validator check
├── conf/ data/ bin/
```

- 命名空间目录不是实体，不放 manifest、不放实现。
- 只有叶子实体和维度目录有 `00_manifest.json`。
- 平台根就是树根；`tree` 是抽象，不建目录。

### 2.3 命名不变量

- 层级只用 `/`。
- 平台实体名、context 名、feature 名只允许 `[a-z][a-z0-9]*`；禁止 `-`、`_`、`.`。
- 文档文件名允许小写 topic 与 `_` 连接多词；已有 `release_<topic>.md`、`_vNN` 版本后缀是唯一例外。
- 全局 ID = 路径点号形式；feature ID = `<entity-id>.<feature>`。
- 跨实体引用只用全 ID，禁止裸名。
- 概念（`infra/os/cloud/server`）只写 `entity.domain/type/tags`，不建资源实例目录。

## 3. 文档路由

按任务读最小集，不全仓扫描。

| 任务 | 必读 |
|---|---|
| 角色权限、交接、写范围 | `AGENTS.d/agent/<role>/rules.md` |
| 新需求分类与方案判定 | `AGENTS.d/agent/process/requirement.md` |
| 变更、迁移、兼容、回滚 | `AGENTS.d/agent/process/change.md` |
| 故障诊断、根因、回归 | `AGENTS.d/agent/process/diagnosis.md` |
| manifest 字段、命名、维度 | `AGENTS.d/project/platform/spec/manifest.md` |
| 任务与进度模型 | `AGENTS.d/project/platform/spec/task.md` |
| workflow 设计 | `AGENTS.d/project/platform/spec/workflow.md` |
| 校验器与 CI | `AGENTS.d/project/platform/spec/validation.md` |
| AI 只读边界 | `AGENTS.d/project/platform/spec/ai.md` |
| 已决策项 | `AGENTS.d/project/platform/decision/landing.md` |
| 需求状态与缺口 | `AGENTS.d/project/platform/status/compliance.md` |
| 工作待办 | `AGENTS.d/project/platform/status/backlog.md` |
| 服务器接维等领域设计 | `AGENTS.d/project/platform/domain/server_acceptance.md` |
| 规则历史、发布说明 | `AGENTS.d/project/platform/history/` |
| 历史架构基线 | `AGENTS.d/archive/v4_landing_plan.md`；仅追溯时读 |

## 4. 角色与写范围

| 角色 | 必读细则 | 可写 |
|---|---|---|
| lead | `AGENTS.d/agent/lead/rules.md` | `AGENTS.md`、`.gitignore`、`AGENTS.d/agent/`、`AGENTS.d/project/platform/{decision,spec,status,history}/`、`AGENTS.d/archive/`、`outputs/output_agent/lead/` |
| dev | `AGENTS.d/agent/dev/rules.md` | `project/`、`AGENTS.d/project/platform/domain/`、`AGENTS.d/project/platform/status/backlog.md` 的 Development 区、`outputs/output_project/`、`outputs/output_agent/dev/` |
| review | `AGENTS.d/agent/review/rules.md` | 仅 `outputs/output_agent/review/`；其余只读 |
| release | `AGENTS.d/agent/release/rules.md` | `AGENTS.d/project/platform/history/release_<topic>.md`、`outputs/output_agent/release/`；`project/` 只读 |

- 无对应细则或细则未加载：不得写。
- 一个路径同一时间只允许一个写 owner。
- `status/backlog.md` 是唯一共享账本：`## 1. Agent structure` 仅 lead 写，`## 2. Development` 由 dev 写自己名下条目，lead 可改全部。
- lead 维护模型、ID/命名、路径登记、流程与最终一致性；不代替 review 出技术结论。
- dev 按实体/feature/维度实现，manifest-first；feature 代码不进 core。
- review 只读，只写评审报告；release 只做冻结/发布，不改代码。

## 5. 文档状态与文件头

| 状态 | 含义 | 引用规则 |
|---|---|---|
| `draft` | 未完成或未自检 | 可跟踪协作；不进基线；不得作为 REF |
| `active` | 已通过自检 | 可跟踪、可引用 |
| `frozen` | 发布或基线冻结 | 只读；与 tag 或基线 commit 同次 |
| `archived` | 历史保留 | 只读；只作历史引用 |

文件头必须是第一段，字段一行一个，日期 `YYYY-MM-DD`：

<!--
status: draft
owner: dev
updated: 2026-12-16
-->

- 必填：`status`、`owner`、`updated`。
- 可选：`source`（派生来源）、`superseded_by`（被替代文件，同时 `archived`）、`confirmed_by`（规范类经 human 确认写 `human`）。
- 新文档默认 `draft`；`draft→active` 需完成 §6.3 自检；`frozen`/`archived` 不回 `active`。
- 内容修改同次更新 `updated`；只改日期不算更新。
- 规范类变更必须有 `confirmed_by: human` 或 commit 内 `Human-Confirmed: yes`。

## 6. 全流程门禁

### 6.1 阶段

1. 接单：读本文件 → §3 路由 → 目标 manifest/文档；确认 Git 根、分支、工作区。
2. 立契：新需求按 `process/requirement.md` 完成 5 元组、四分类、第二来源检查；缺项停止。
3. 设计：先改 `00_manifest.json`，再改 payload；契约/结构变更按 `process/change.md`。
4. 实现：feature 代码只在所属实体维度内；core 只加通用能力；同次更新 manifest 与文档。
5. 验证：跑 §6.2 全部命令；失败按 `process/diagnosis.md` 定位，不得先改代码。
6. 评审：review 按 `process/requirement|change|diagnosis.md` 检查分类、影响面、证据；blocker 未关闭不交付。
7. 提交：只 add 本任务路径；commit `<type>(<scope>): <summary>`。
8. 交付：给出命令、结果摘要、diff；需要发布走 `AGENTS.d/agent/release/rules.md`。

### 6.2 验证命令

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

### 6.3 自检清单

- [ ] 路径已登记；owner 与访问条件匹配；无未登记目录或文件。
- [ ] 命名合规；无空格、中文、大写、状态词、临时词。
- [ ] 文档头完整；`source`/`superseded_by` 一致；`draft` 未被引用。
- [ ] 内容单一用途；引用的路径存在。
- [ ] 无密钥、真实凭据、大文件、生成物、临时文件。
- [ ] `git status --short` 仅本任务文件；`git diff --check` 通过；diff 已读。

## 7. 待办与状态

- 唯一工作待办：`AGENTS.d/project/platform/status/backlog.md`，两区：`Agent structure`、`Development`。
- `Agent structure` 项写：问题、变更、影响面、验收、owner、状态。
- `Development` 项必须按 `process/requirement.md` 写全 5 元组、分类、第二来源检查、反例测试、manifest diff、验收。
- 状态只取 `open | doing | blocked`；完成后删除行，结果由 `status/compliance.md` 或提交历史承载。
- 需求状态矩阵只写 `status/compliance.md`，用 `backlog: <ID>` 引用待办，不复述。
- 已决策只写 `decision/landing.md`；未决项只写 `backlog.md`。

## 8. 变更、归档与清理

- 结构性变更按 `process/change.md`；先改契约，再改实现，同次改文档、脚本、测试。
- 规则废弃：移入 `AGENTS.d/archive/` 或标 `archived` + `superseded_by`；不静默删除。
- 规则升级：旧规则进 `history/rule_history.md` 并标 `archived`。
- 同任务内清理残留：旧路径引用、空目录、临时文件、失效链接。
- 不留下悬空引用：改路径必须同次全局替换并搜索验证。

## 9. Git 规则

- 开工前 `git rev-parse --show-toplevel` 必须等于工作区根；`git status --short --branch` 记录分支、HEAD、未提交改动。
- 写入前重查 `git status --short`；有非本任务改动则停止。
- 不自行切分支、merge、rebase、push，任务明确要求除外。
- 未经 human 确认不执行 `push --force`、`reset --hard`、`clean -fd` 或公共历史改写。
- 推送失败：保留本地 commit，报告远端错误；未成功不得声称已推送。
- 只 `git add <精确路径>`；禁止 `git add -A`、`git add .`。
- 一次 commit 一个任务或一个目录主题；不混无关输出、格式化、顺手修复。
- 提交信息：`<type>(<scope>): <summary>`；type 取 `docs|feat|fix|chore|release`。
- 重命名用 `git mv`；删除前查引用；不删他人未提交内容。
- 入库：`project/` 源码与构建配置、`AGENTS.md`、`.gitignore`、`AGENTS.d/`（`raw/` 除外）、已登记留存文件。
- 不入库：`outputs/` 中间产物、`AGENTS.d/raw/`、缓存、日志、大文件、密钥、真实凭据。

## 10. 违规与升级

- 未登记路径、越权写入、密钥、状态违规、历史破坏：停止，保留现场，报告 lead/human。
- 不自行删除证据，不擅自回滚他人改动。
- 规范升级：human 确认后更新本文件；旧规则进 `history/rule_history.md`。

## 11. AI 读写效率

- 一行一条规则；只写可执行约束，不写背景、形容词、口号。
- 全局规则只写一次；角色细节只写角色细则，其余用路径引用。
- 表格只做映射；列表只做规则；代码块只放命令与模板。
- 每条门禁必须有命令或检查项；无检查项的规则删除。
- 文档首屏给结论或当前状态；细节后置。
- 任务开始只读最小集：本文件 → §3 路由 → 目标 manifest/文档。
- 变更只改必要文件；不边做边重构无关内容。
- 多值字段用数组；单值才用 scalar；禁止逗号分隔字符串。
- 稳定高频检查必须脚本化：默认跑 `make check` 或 `tooling/check/check.ps1`，LLM 只解释失败。
- 校验规则变更时同次更新 `tooling/validator` 与 `tooling/check`，规则与脚本不得漂移。
- 证据 = 命令 + 结果摘要 + diff；禁止“应该可以”。
- 新规则先 `draft`；human 确认后 `active`；旧规则 `archived`。
