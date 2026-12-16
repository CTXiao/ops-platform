<!--
status: active
owner: lead
updated: 2026-12-16
confirmed_by: human
-->
# AGENTS.md

本文件是工作区唯一总则。所有 agent 在创建、修改、移动、删除文件前必须读取本文件及 §3 对应细则。

## 1. 效力与根边界

- 优先级：human 明确指令 > 本文件 > `docs/agent/<agent>/rules.md` > 局部说明。
- 冲突、缺信息或目标路径未登记：停止写入，报告 lead；不得自行扩大写范围。
- 工作区根 = 本文件所在目录；所有相对路径以此为准。
- 唯一 Git 根 = 工作区根；`.git` 只允许出现在根。
- `project/` 是普通子目录，不是独立仓库；禁止在 `project/` 内执行 `git init`。
- 如确需改为独立仓库或子目录仓库：先由 human 确认并更新本文件，再执行。
- 路径段仅允许 ASCII `a-z0-9_-`；扩展名点、根文件 `.gitignore`、Git 内部目录 `.git/` 例外；`AGENTS.md` 是唯一大小写例外。
- 目录名用小写单数；`docs/`、`outputs/` 及其预设子目录名不受单数限制。
- 文件名用 `<topic>.<ext>`；序号用 `NN_`；版本用 `<topic>_vNN.<ext>`。
- 目录名禁止状态、阶段、版本；文件名只允许 `_vNN` 版本后缀。
- 状态/阶段词指 `draft|active|frozen|archived|wip|todo` 等；用途名 `release` 不在此限。
- 禁止 `new|final|temp|tmp|draft|latest|old|bak|backup|copy|misc` 等临时或模糊词。
- 禁止空格、中文、大写（`AGENTS.md` 除外）和无意义缩写。

## 1.1 平台模型与命名不变量

- 目标：`project/platform/` 是唯一开发根；`project/` 只是 workspace 容器。
- 整个 `platform` 是树；`tree` 是抽象，不是目录；禁止创建 `tree/`。
- 允许固定命名空间目录：`core/`、`module/`、`flow/`、`extension/`、`tooling/`；命名空间不是实体，不放 manifest 和实现。
- `module/` 下 context 只取 `server/network/os/service/cluster/cloud`；`core/` 下 context 取 `runtime/api/store/registry/ai/shell/config/plugin`。
- 只允许叶子目录承载实体实现；实体/维度叶子必须有 `00_manifest.json`。
- 实体名、context 名、feature 名只允许 `[a-z][a-z0-9]*`；不使用 `-`、`_`、`.` 作为命名分隔符。
- 层级只用 `/`；类型由命名空间表达，不再使用 `core-`、`mod-`、`flow-`、`ext-` 前缀。
- 全局 ID = 路径点号形式；feature ID = `<entity-id>.<feature>`；跨模块引用只用全 ID。
- `module` 必须写 `responsibilities`，且至少有一个 feature 或子模块；没有真实内容的模块不建叶子目录，只登记为候选。
- feature 名按动作/结果命名；模块名按被管理对象命名，不把动作写进模块名。
- 概念（`infra/os/cloud/server`）只放 `entity.domain/type/tags` 和命名空间，不建资源实例目录。

## 2. 路径登记与扩展

- 下表是唯一路径登记表；未登记路径不得创建文件或目录。
- 先登记、后创建；登记与创建放在同一任务、同一 commit。
- 扩展时在表内追加行，至少写：路径、层级、归属、阶段/用途、访问条件。
- 未覆盖场景不得用根目录、`outputs/` 或任意新目录兜底。

| 路径 | 层级 | 归属 | 阶段/用途 | 访问条件 |
|---|---|---|---|---|
| `AGENTS.md` | L0 | lead | 通用；总则、路径登记、状态闸门 | 全员读；仅 lead 写；结构变更需 human 确认 |
| `.gitignore` | L0 | lead | 通用；Git 忽略规则 | 全员读；仅 lead 写 |
| `docs/` | L1 | lead | 通用；阅读文本容器，不放过程产物 | 全员读；仅对应子目录 owner 写 |
| `docs/agent/<agent>/` | L2 | 对应 agent | 通用；agent 执行细则 | 全员读；agent 只写本目录；lead 可写全部 |
| `docs/platform/` | L2 | dev/release | 平台规则、计划、发布说明、规则历史 | 全员读；dev 写规则/计划；release 写 `release_*.md`；lead 写 `rule_history.md`/规范；其他只读 |
| `docs/temp/` | L2 | lead | 外部原始附件，忽略不入库 | 全员读；仅 lead 写；禁止提交 |
| `outputs/` | L1 | lead | 开发/过程；过程输出容器，不放源码或交付主体，默认不入库 | 全员读；仅对应子目录 owner 写 |
| `outputs/output_agent/<agent>/` | L2 | 对应 agent | 开发/过程；agent 工作产出与评审报告 | 本 agent 写；全员读；不作为权威来源 |
| `outputs/output_project/` | L2 | dev | 开发/过程；项目测试、构建、过程记录 | dev 写；review/release 读；不得放源码 |
| `outputs/output_<topic>/` | L2 | lead 指定 | 其他；按用途归档输出 | 具体 topic 先登记；未登记禁止创建；默认 ignore |
| `project/` | L1 | dev | workspace 容器；只放 `platform/` | 全员读；dev 写；review/release 只读 |
| `project/platform/` | L2 | dev | 唯一开发根、唯一树根 | 全员读；dev 写；review/release 只读 |
| `project/platform/<namespace>/` | L3 | dev | `core/module/flow/extension/tooling` 命名空间 | 只登记命名空间；不放 manifest/实现 |
| `project/platform/<namespace>/<entity>/` | L3 | dev | 叶子实体 | 创建前确认 ID；全员读；dev 写 |
| `project/platform/<namespace>/<entity>/**` | L4+ | dev | 实体维度、payload、代码内部 | 全员读；dev 写；不得越出实体 |
| `project/platform/conf/` | L3 | dev | 配置；真实凭据不入库 | 全员读；dev 写 |
| `project/platform/data/` | L3 | dev | 运行数据；仅 manifest 入库 | 全员读；dev 写；内容 ignore |
| `project/platform/bin/` | L3 | dev | 构建产物；仅 manifest 入库 | 全员读；dev 写；内容 ignore |

- `<agent>` 仅取 `lead|dev|review|release`；新增角色必须先在本表登记。
- 实体路径可含 context 和子实体，例如 `module/cluster/k8s/pod`；仍受同一命名/ID 规则约束。
- `<module>` 为小写单数技术模块名；不得含状态、阶段、版本或临时词。
- `<topic>` 为具体用途名；首次创建 `outputs/output_<topic>/` 前必须在本表新增该具体路径。
- `docs/`、`outputs/` 下 L2 默认不再建子目录；确需分层，先登记具体路径。
- 根目录只允许 `AGENTS.md`、`.gitignore`、`.git/` 和三个预设目录；禁止散落脚本、日志、配置文件、临时文件。
- `project/` 根只允许 `platform/`；`project/platform/` 根只允许 `00_manifest.json`、`Makefile` 和命名空间目录。
- V4 项目根 = `project/platform/`；`project/platform/00_manifest.json` 是树根；其下 `core/`、`module/`、`flow/`、`extension/`、`tooling/`、`conf/`、`data/`、`bin/`。
- `data/`、`bin/` 仅 `00_manifest.json` 入库；`infra/os/cloud/server` 禁止作为目录。
- 目录本身不承载 `status`；目录内文档按 §4 独立标注，源码状态由对应文档承载。

## 3. Agent 与细则映射

| Agent | 必读细则 | 默认写范围 |
|---|---|---|
| lead | `docs/agent/lead/rules.md` | `AGENTS.md`、`.gitignore`、`docs/agent/`、`docs/platform/`、`outputs/output_agent/lead/` |
| dev | `docs/agent/dev/rules.md` | `project/`、`docs/platform/`、`outputs/output_project/`、`outputs/output_agent/dev/` |
| review | `docs/agent/review/rules.md` | 仅 `outputs/output_agent/review/`；其余只读 |
| release | `docs/agent/release/rules.md` | `docs/platform/release_*.md`、`outputs/output_agent/release/`；`project/` 只读 |

- 无对应细则或细则未加载：不得执行写操作。
- 一个路径同一时间只允许一个写 agent；review 全程只读。
- lead：维护平台模型、ID/命名、虚拟视图、路径登记和全流程规则；拥有最终一致性检查权。
- dev：按 module/feature/dimension 实现；manifest-first；禁止把 feature 代码写进 core。
- review：按 manifest/ID/维度/契约/构建测试做契约评审；只写评审报告。
- release：只做冻结/发布；冻结前跑全量门禁；不改代码。

## 4. 状态、转换与自检

| 状态 | 含义 | Git 与引用规则 |
|---|---|---|
| `draft` | 未完成或未自检 | 可工作区保存；可跟踪用于协作；不进发布基线，不作为其他文件 REF |
| `active` | 已通过 §4 自检 | 可跟踪、可引用；内容修改同次更新 `updated` |
| `frozen` | 发布或基线冻结 | 对应发布/基线 commit 或 tag；之后只读 |
| `archived` | 历史保留 | 只读、可查；不复用其文件名写新内容 |

- `REF` 指其他文件把本文件作为有效依据引用；新建引用只允许 `active`/`frozen`，`archived` 只能作为历史引用。
- 新文档默认 `draft`；新源码不写状态头，其方案文档默认 `draft`。
- `draft→active`：owner 完成 §4.1 全部自检，改 `status` 和 `updated`；未自检不得转。
- `active→frozen`：仅 release 在发布/基线冻结时执行，与 tag 或基线 commit 同次。
- 任意`→archived`：仅 human 或规范升级触发；写原因；可编辑的被替代文件写 `superseded_by`。
- `frozen`/`archived` 不回到 `active`；需要新 `_vNN` 文件或新 topic，并写 `source`。

### 4.1 自检闸门（§4 自检）

- [ ] 路径在 §2 登记；owner 与访问条件匹配；无未登记目录或文件。
- [ ] 路径、文件名合规；无空格、中文、大写（根 `AGENTS.md` 除外）、状态词、临时词。
- [ ] 文档头含 `status`、`owner`、`updated`；替代关系 `source`/`superseded_by` 正确。
- [ ] 内容单一用途；引用的路径存在；`draft` 未被当作 REF。
- [ ] 无密钥、真实凭据、大文件、生成物、临时文件；`.gitignore` 已覆盖。
- [ ] `git status --short` 仅本任务文件；`git diff --check` 通过；diff 已读。

## 5. 文件头

- 适用范围：`AGENTS.md`、`docs/**/*.md`、`outputs/**/*.md`、说明性 `.txt`。
- `project/` 源码、构建配置、测试数据不写状态头；其状态由对应文档承载。
- 头部必须是文件第一段；字段一行一个；日期用 `YYYY-MM-DD`。
- 模板：

<!--
status: draft
owner: dev
updated: 2026-12-15
-->

- `owner` 取值：`lead|dev|review|release|human`。
- `source`：可选；本文件派生或替代的来源路径。
- `superseded_by`：可选；仅可编辑的被替代文件使用；填替代路径并同时 `status: archived`；`frozen` 文件不改，由新文件 `source` 记录替代关系。
- `confirmed_by`：可选；规范类变更经 human 确认后写 `human`；未确认不得写。
- `updated`：每次改内容同次更新；只改日期不算更新。

## 6. Git 规则

### 6.1 仓库与开工检查

- 开始任务前执行 `git rev-parse --show-toplevel`，结果必须等于工作区根。
- 执行 `git status --short --branch`，记录当前分支、HEAD 和未提交改动。
- 每次创建、修改、重命名、删除前重查 `git status --short`；不得凭旧状态写入。
- 工作区存在非本任务改动：停止，不覆盖、不 stash、不 checkout 丢弃他人改动。
- 不自行切换分支、merge、rebase、push；任务明确要求除外。
- 未经 human 明确确认，不执行 `push --force`、`reset --hard`、`clean -fd` 或公共历史改写。
- 推送失败：保留本地 commit，报告远端错误；禁止改写历史；未成功不得声称已推送。

### 6.2 跟踪范围

- 入库：`project/` 源码、构建与发布配置；`AGENTS.md`；`.gitignore`；`docs/` 关键规范、计划、方案；已登记留存文件。
- 默认不入库：`outputs/` 全部中间产物；临时、生成、缓存、日志、大文件；密钥与真实凭据。
- `draft` 可跟踪用于协作，但不得进入发布基线，不得作为其他文件 REF。
- 需要留存 `outputs/` 文件：先在 §2 登记具体路径，再由 lead 精确放行 `.gitignore`；禁止 `git add -f` 绕过。
- 未登记文件、密钥、凭据、私钥禁止提交；发现即停止并报告。

### 6.3 变更与提交

- 只 `git add <精确路径>`；禁止 `git add -A`、`git add .` 收编未知改动。
- 一次 commit 只做一个任务或一个目录主题；不混入无关输出、格式化、顺手修复。
- 提交信息格式：`<type>(<scope>): <summary>`；type 取 `docs|feat|fix|chore|release`。
- 示例：`docs(agent-rules): add path registry and status gates`。
- 重命名用 `git mv`；替代用新文件加 `source`/`superseded_by`；不删除历史。
- 删除文件前检查引用；不得删除他人未提交内容。
- 提交前必须通过 §7 验证闸门；测试、构建、校验器任一失败不得提交为完成。

## 7. Agent 全流程闸门

1. 接单：读本文件→§3 对应细则→目标 manifest/文档；确认 Git 根、分支、工作区。新需求先走 09。
2. 立契：按 09 写清对象/动作/生命周期/边界/变化轴，完成四分类与第二来源检查；缺项停止。
3. 设计：先改 `00_manifest.json`（entity/features/dimensions/contracts），再改 payload；契约或结构变更走 10。
4. 实现：feature 代码只在所属实体维度内；core 只加通用能力；同次更新 manifest 和 docs。
5. 验证：跑 §7.1 全部命令；失败按 11 诊断，不得直接改代码。
6. 评审：review 按 09/10/11 的契约、影响面、证据逐项审；blocker 未关闭不得交付。
7. 提交：只 add 本任务路径；commit `<type>(<scope>): <summary>`；不混 outputs/temp。
8. 交付：记录命令、结果摘要、diff；需要发布时走 release 细则。

### 7.1 验证命令

```bash
# 一键门禁（Linux）
cd project/platform && make check

# 分步
python project/platform/tooling/validator/validate.py --root project/platform
cd project/platform/core && go test ./... && go build -o ../bin/ops-platform ./cmd/ops-platform
cd project/platform/core/shell && npm run build
```

- Windows 一键：`project/platform/tooling/check/check.ps1`。

- 有 API/前端改动时追加冒烟：`/healthz`、任务创建/查询、静态页 200。
- 有对象/能力/维度变更时追加：`00_manifest.json` 存在、feature ID 唯一、维度引用可解析。

### 7.2 流程索引

- 新需求分类与方案判定：`docs/platform/09_requirement_flow.md`。
- 变更、迁移、兼容、回滚：`docs/platform/10_change_flow.md`。
- 故障诊断、根因、回归：`docs/platform/11_diagnosis_flow.md`。
- 评审、发布：`docs/agent/review/rules.md`、`docs/agent/release/rules.md`。

## 8. 违规与升级

- 发现未登记路径、越权写入、密钥、状态违规或历史破坏：停止，保留现场，报告 lead/human。
- 不自行删除证据，不擅自回滚他人改动。
- 规范升级：human 确认后更新本文件；旧规则进 `docs/platform/rule_history.md` 并标 `archived`。

## 9. docs 更新与迭代

- `docs/` 是活文档；允许在开发中持续修订，但禁止静默改变已生效规则。
- 变更分级：
  - 编辑性：错别字、格式、失效链接、无含义变化的措辞；owner 直接改，更新 `updated`，不需 human。
  - 内容性：计划、方案、范围、验收、设计决策变化；`draft` 直接改；`active` 先在任务 diff 或 `outputs/output_agent/<agent>/` 草案中提出，经 review 和 human 确认后原位改，同次更新 `updated`。
  - 规范性：本文件、路径/归属/访问、状态定义、Git 规则、目录结构；先提出变更，经 human 确认后原位改或新建规则；未确认不写入 `active`。
- 未确认的新文档/新版本保持 `draft`，不得作为 REF，不得据此批量迁移文件；`active` 文件未确认前不得改。
- human 确认记录：commit message 加 `Human-Confirmed: yes`；规范类文档头加 `confirmed_by: human`。
- 每次 docs 修改同次更新 `updated`；只改日期不算更新。
- 规则不再适用：不删除；标 `archived` 并注明替代；执行时只以 `active`/`frozen` 为准。
- 规则变更必须写：旧行为、新行为、影响路径、迁移/回滚方式；不写空泛原则。
- 变更后清理引用：更新指向旧规则的链接/路径；不得让 `draft`/`archived` 继续作为有效 REF。
- 无法判断级别：按更高一级处理，先问 human。
- 待确认项必须有 owner、建议默认、触发条件；触发后按默认执行或标 `blocked`，不开放无限期。
- 已决策只写 `00_landing_decisions.md`；未决/缺口只写 `07_v4_compliance.md`；同一信息只保留一处。
- 过期/废弃项标 `archived` 并写替代；残留临时文件、旧 manifest、空概念目录在同一任务清理。

## 10. AI 读写与执行效率（全局）

- `docs/` 子目录不重复加 `doc_` 前缀；按主题/实体分；生命周期阶段（dev/release）不建顶层目录。
- 发布说明用 `docs/platform/release_<topic>.md`，不建 `release/` 目录。
- 一行一条规则；只写可执行约束，不写背景、形容词、口号。
- 全局规则只写一次；角色细节只写对应 agent 细则，用路径链接。
- 表格只做映射；列表只做规则；代码块只放命令/模板。
- 每条 gate 必须有命令或检查项；无检查项的规则删除。
- 文档首屏给结论/当前状态；细节后置；长文按主题拆分。
- 任务开始只读最小集：本文件→角色细则→目标 manifest/文档；禁止全仓扫描。
- 变更只改必要文件；禁止边做边重构无关内容。
- 跨模块引用只用 canonical ID；禁止裸名。
- 多值字段必须用数组（`files/tags/dims/checks`）；单值才用 scalar，禁止用逗号分隔字符串。
- 稳定、高频检查必须脚本化：默认跑 `make check` 或 `tooling/check/check.ps1`，LLM 只解释失败。
- 校验规则变更时，同次更新 `tooling/validator` 和 `tooling/check`；规则与脚本不得漂移。
- 证据 = 命令 + 结果摘要 + diff；禁止“应该可以”。
- 新规则先 `draft`；human 确认后 `active`；旧规则 `archived`。
