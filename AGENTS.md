<!--
status: active
owner: lead
updated: 2026-12-15
confirmed_by: human
-->
# AGENTS.md

本文件是工作区唯一总则。所有 agent 在创建、修改、移动、删除文件前必须读取本文件及 §3 对应细则。

## 1. 效力与根边界

- 优先级：human 明确指令 > 本文件 > `docs/doc_agent_details/<agent>/rules.md` > 局部说明。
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
| `docs/doc_agent_details/<agent>/` | L2 | 对应 agent | 通用；agent 执行细则 | 全员读；agent 只写本目录；lead 可写全部 |
| `docs/doc_dev/` | L2 | dev | 初始化/计划/方案/开发；过程阅读文本 | 全员读；dev 写；release 冻结时仅改 `status`/`updated`；其他只读 |
| `docs/doc_dev/platform/` | L3 | dev | 平台规则、manifest/workflow 规范 | 全员读；dev 写；其他只读 |
| `docs/doc_dev/platform/schema/` | L4 | dev | JSON Schema（manifest/workflow/task） | 全员读；dev 写；其他只读 |
| `docs/doc_dev/platform/template/` | L4 | dev | manifest/workflow 模板 | 全员读；dev 写；其他只读 |
| `docs/doc_dev/platform/example/` | L4 | dev | 任务/workflow 示例 | 全员读；dev 写；其他只读 |
| `docs/doc_release/` | L2 | release | 发布/回滚/版本；发布阅读文本 | 全员读；release 写；其他只读 |
| `docs/doc_resources/` | L2 | lead | 通用；参考资料 | 全员读；仅 lead 写；引用须注明来源 |
| `outputs/` | L1 | lead | 开发/过程；过程输出容器，不放源码或交付主体，默认不入库 | 全员读；仅对应子目录 owner 写 |
| `outputs/output_agent/<agent>/` | L2 | 对应 agent | 开发/过程；agent 工作产出与评审报告 | 本 agent 写；全员读；不作为权威来源 |
| `outputs/output_project/` | L2 | dev | 开发/过程；项目测试、构建、过程记录 | dev 写；review/release 读；不得放源码 |
| `outputs/output_<topic>/` | L2 | lead 指定 | 其他；按用途归档输出 | 具体 topic 先登记；未登记禁止创建；默认 ignore |
| `project/` | L1 | dev | 开发/交付；代码与交付主体 | 全员读；dev 写；review/release 只读 |
| `project/<module>/` | L2 | dev | 开发/交付；单个交付模块 | 创建前确认模块名合规；全员读；dev 写 |
| `project/<module>/**` | L3+ | dev | 开发/交付；模块内源码、测试、配置 | 全员读；dev 写；遵循语言惯例，不得越出模块 |

- `<agent>` 仅取 `lead|dev|review|release`；新增角色必须先在本表登记。
- `<module>` 为小写单数技术模块名；不得含状态、阶段、版本或临时词。
- `<topic>` 为具体用途名；首次创建 `outputs/output_<topic>/` 前必须在本表新增该具体路径。
- `docs/`、`outputs/` 下 L2 默认不再建子目录；确需分层，先登记具体路径。
- 根目录只允许 `AGENTS.md`、`.gitignore`、`.git/` 和三个预设目录；禁止散落脚本、日志、配置文件、临时文件。
- `project/` 根只允许 `manifest.json`、V4 固定子目录和构建入口文件（如 `Makefile`、`package.json`）；入口文件由 dev 维护。
- V4 项目根 = `project/`；`project/manifest.json` 是树根；其下 `platform/`（平台分支）与 `infra/os/service/cluster/cloud/` 资源分支、`workflows/`、`extensions/`、`conf/`、`data/`、`bin/`；`data/`、`bin/` 仅 manifest 入库。
- 目录本身不承载 `status`；目录内文档按 §4 独立标注，源码状态由对应文档承载。

## 3. Agent 与细则映射

| Agent | 必读细则 | 默认写范围 |
|---|---|---|
| lead | `docs/doc_agent_details/lead/rules.md` | `AGENTS.md`、`.gitignore`、`docs/doc_agent_details/`、`docs/doc_resources/`、`outputs/output_agent/lead/` |
| dev | `docs/doc_agent_details/dev/rules.md` | `project/`、`docs/doc_dev/`、`outputs/output_project/`、`outputs/output_agent/dev/` |
| review | `docs/doc_agent_details/review/rules.md` | 仅 `outputs/output_agent/review/`；其余只读 |
| release | `docs/doc_agent_details/release/rules.md` | `docs/doc_release/`、`outputs/output_agent/release/`；`project/` 只读 |

- 无对应细则或细则未加载：不得执行写操作。
- 一个路径同一时间只允许一个写 agent；review 全程只读。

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

## 7. 最小执行流程

1. 读本文件，再读 §3 对应细则。
2. 确认 Git 根、分支、工作区；有他人未提交改动则停止。
3. 查 §2 路径；未登记先登记，再创建。
4. 小步修改；同步文档头、状态、`source`/`superseded_by`。
5. 运行验证，完成 §4.1 自检，复核 `git diff`。
6. 精确 `git add` 并提交；不夹带无关文件。

## 8. 违规与升级

- 发现未登记路径、越权写入、密钥、状态违规或历史破坏：停止，保留现场，报告 lead/human。
- 不自行删除证据，不擅自回滚他人改动。
- 规范升级：human 确认后更新本文件；旧规则进 `docs/doc_resources/` 并标 `archived`。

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
