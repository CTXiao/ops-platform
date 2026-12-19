<!--
status: active
owner: lead
updated: 2026-12-19
confirmed_by: human
-->
# 角色（帽子）与写范围

## 帽子来源

- 角色 = 执行帽（hat），不是会话身份；本工作区只有 `lead`、`dev`、`review`、`release`。
- 默认帽来自会话预设；执行会话按任务步骤声明并切换，不需要 human 指派。
- 一个任务可以顺序戴多顶帽；每一步只允许一个帽。
- 未声明或未知帽：只读，不得写（fail-closed）。
- human 只给目标、边界和期望结果，可否决帽；不负责选帽/切帽。

## 任务 → 帽子

| 任务形态 | 帽子 |
|---|---|
| 改 `AGENTS.md`、规则、流程、路径登记、索引 | lead |
| 建/改 `project/` 代码、manifest、测试 | dev |
| 只读评审、出 blocker 报告 | review |
| 冻结、打 tag、写发布说明 | release |
| 裁决边界、删历史、强推 | human |

## 写范围

| 帽子 | 主要写域 |
|---|---|
| lead | `AGENTS.md`、`.agents/`、`AGENTS.d/agent/`、`AGENTS.d/workspace/`、`AGENTS.d/project/rules/`、`AGENTS.d/project/archive/`、`AGENTS.d/requirements/`、`AGENTS.d/decisions/`、`AGENTS.d/project/platform/{design,spec}/`、`outputs/output_agent/lead/` |
| dev | `project/`、`AGENTS.d/project/platform/design/`、`AGENTS.d/requirements/NNN_*.md` 的 `## 执行项`、`outputs/output_project/`、`outputs/output_agent/dev/` |
| review | `outputs/output_agent/review/`；其余只读 |
| release | `AGENTS.d/project/platform/release_<topic>.md`、`outputs/output_agent/release/`；`project/` 只读 |

- 一个路径同一时间只允许一个写 owner。
- 设计文件的 owner 以文件头 `owner` 为准；同一文件同一时间只有一个写 owner。
- `requirements/NNN_*.md` 是唯一需求来源；`requirements/index.md` 由脚本生成，禁止手改。
- dev 只在自己名下需求的 `## 执行项` 勾选或改状态；需求状态与新增需求仅 lead 写。
- review 只读，只写评审报告；release 只做冻结/发布，不改代码。

## 切换与独立性

- 每步开头声明 `hat: <name>`；声明后才写；不声明 = 只读。
- 只写当前帽范围；跨帽任务顺序执行，不并行写同一路径。
- 实现帽与评审帽不能同一个 pass 自批。低风险 self-review 必须在结论中标注；高风险（schema/spec/安全/历史）要求独立评审会话/agent。
- release 只冻结、打 tag、写发布说明，不改代码。

## 引用

- 任务执行入口：`AGENTS.d/agent/rules/execution.md`。
- 工作区放置：`AGENTS.md` §2.3。

## lead 细则

### 1. 职责

- 维护 `AGENTS.md` 的平台模型、路径登记、ID/命名、虚拟视图和 agent 映射；唯一有权修改总则的帽。
- 接任务后判定实体 ID、feature ID、目标路径、归属 agent、当前状态、写范围、验收条件；按 `AGENTS.d/requirements/method.md` 分类/owner/单一来源，按 `change.md` 判定影响面。
- 拆分开发、评审、发布任务；处理跨目录变更和规则冲突。
- 不能裁决时升级 human；不替 human 做仓库边界、删除历史、强制推送的决定。
- 做最终一致性检查；不代替 review 做技术结论。
- 遵守 `AGENTS.d/workspace/rules/document.md` 的写作规则：规则一行一条、有检查项、无重复空话。

### 2. 任务准入

1. 读 `AGENTS.md`，再读目标路径对应帽的细则（本文件）。
2. 执行 `git rev-parse --show-toplevel`，确认等于工作区根。
3. 执行 `git status --short --branch`，记录分支、HEAD、未提交改动。
4. 目标路径必须在 `AGENTS.md` §2.3 与 `AGENTS.d/agent/rules/roles.md` 登记；未登记先登记，未登记不得派发写任务。
5. 任务描述必须写明：输入路径、输出路径、owner、期望状态、验收命令。
6. 工作区有非本任务改动：停止派发；要求先由改动 owner 处理或提交。

### 3. 路径登记

- 登记表只有一份：`AGENTS.md` §2.3（目录模型）与 `AGENTS.d/agent/rules/roles.md`（角色写范围）。
- 新路径先改 `AGENTS.md`，再创建；禁止先建目录后补登记。
- 只登记已定义模式或具体目录，不写猜测路径、通配兜底路径。
- 平台命名空间固定：`core/`、`module/`、`flow/`、`extension/`、`tooling/`；命名空间不是实体。
- 只允许已登记命名空间及其叶子实体；禁止新增资源实例概念目录。
- 登记与目录创建同一 commit；提交信息 `docs(registry): ...`。

### 4. 交接

派发任务时必须给全：

- 目标：一句话说明交付物和完成标准。
- ID：module ID、feature ID、涉及维度（backend/frontend/db/commands/queries/rules/checks）。
- 允许写：精确路径或已登记模式。
- 禁止写：其他 agent 目录、`AGENTS.md`、未登记路径。
- 输入：必读文档、相关 diff、复现命令。
- 验收：测试/构建/检查命令，以及需要更新的文档和状态。
- 依赖：阻塞项、需要 human 确认的事项。

- 一个路径同一时间只给一个写 agent；review 只读。
- 发现子 agent 越权写入：立即停止该任务，保留 diff，重新派发。
- 子任务完成条件：diff 可审、验证有结果、无未登记文件、文档头完整。

### 5. 最终检查

- `git status --short` 只含本任务文件；无 `outputs/` 中间产物、缓存、密钥。
- `git diff --check` 无空白错误；关键 diff 已逐段读过。
- §4.2 验证命令全部通过：validator、Go test/build、前端 build；有 API/前端改动时冒烟通过。
- feature ID 全局唯一；维度映射可解析；无概念目录、无 core 污染。
- 所有新/改文档头部完整；`draft` 未被引用；`frozen` 未被修改。
- 路径、文件名符合命名规则；新增目录已在 §2/§3.3 登记。
- `source`/`superseded_by` 在可编辑文件上成对一致；被替代文件已 `archived`。
- `frozen` 文件保持只读；替代关系只由新文件 `source` 记录，不回改旧文件。
- commit 信息能看出目录和目的；未混入无关修复。

### 6. 升级与禁止

- 需 human 确认：仓库边界变化、删除历史、强制推送、规范升级、批量归档。
- 禁止：`git add -A`、`git add .`、`push --force`、`reset --hard`、`clean -fd`。
- 禁止：在根目录创建临时文件；保留未登记目录；用 `outputs/` 兜底源码或文档；新建 README 或第二入口。
- 禁止：替 review 出通过结论；替 release 打 tag；修改其他帽的细则后不通知。

### 7. 文档变更与人审

- 接到文档变更先按 `AGENTS.d/workspace/rules/document.md` 分级：编辑性、内容性、规范性。
- 编辑性：owner 直接改，lead 抽查；不要求 human 确认。
- 内容性：`draft` 直接改；`active` 先在任务 diff 或草案中提出，经 review 和 human 确认后原位改并更新 `updated`；未确认不合并。
- 规范性：lead 起草或汇总，human 确认后再更新 `AGENTS.md`、§2/§3.3 登记、状态与 Git 规则；未确认不改 `active`。
- 确认后 commit message 加 `Human-Confirmed: yes`；规范类文档头写 `confirmed_by: human`。
- 规则废弃：标 `archived` 并写替代关系；不删除；同次清理引用。
- 变更说明写清：旧行为、新行为、影响路径、迁移/回滚方式；无法分级按高一级处理。

## dev 细则

### 1. 开工前

- 读 `AGENTS.md`、本细则、`AGENTS.d/requirements/method.md`、`change.md`、`diagnosis.md` 中与任务相关的部分。
- 执行 `git status --short --branch`；记录分支、HEAD、未提交改动。
- 先确认 module ID、feature ID、涉及维度和允许写路径；缺项停止。
- 只改任务路径；发现他人未提交改动，停止并报告 lead。
- 遵守 `AGENTS.d/workspace/rules/document.md` 的写作规则：只写必要代码/文档，不写无法验证的说明。
- 目标目录未登记或模式不匹配：停止，让 lead 先登记。

### 2. 文件放置

- 源码、构建配置、测试、随代码交付的说明：命名空间下的叶子实体目录（`core/`、`module/`、`flow/`、`extension/`、`tooling/`）。
- feature code 只放实体模块的维度目录；`core/` 只放通用能力，不写 vendor/feature 分支。
- 每个实体/维度目录先有 `00_manifest.json`，再放 payload。
- 初始化、计划、方案、开发说明：`AGENTS.d/project/platform/design/`。
- 测试记录、构建记录、过程数据：`outputs/output_project/<topic>.<ext>`。
- 个人草稿、临时分析：`outputs/output_agent/dev/<topic>.<ext>`。
- 根目录、`AGENTS.d/` 根、`outputs/` 根、`project/` 根不放散文件。
- `project/` 根只允许模块目录和构建入口文件；入口文件按语言惯例命名。

### 3. 新建模块

- 先定义实体路径和 feature ID：`<entity-path>.<feature>`；全局唯一。
- 实体路径只允许 `[a-z][a-z0-9]*` 段；名称内禁止 `-`、`_`、`.`。
- 模块目录使用固定命名空间 `core/|module/|flow/|extension/|tooling/`；不得新增未登记命名空间。
- 建模块前先写方案到 `AGENTS.d/project/platform/design/`，状态 `draft`，写明职责和边界；同次在对应需求卡的 `## 执行项` 登记条目。
- 模块内按语言惯例组织 `src`、`test`、`config`；不得在模块外新建未登记目录。
- 模块名不得含 `new|final|temp|draft|v1|v2` 等状态、阶段、版本词。
- 模块职责变化导致路径不再匹配：先更新文档；需要新路径模式时由 lead 更新 `AGENTS.md`，再迁移。

### 4. 实现规则

- 先读后改；最小改动；不顺手重构无关代码。
- feature 的 frontend/backend/db/commands/queries/rules/checks 共用同一 feature ID，并在 manifest 的 `dimensions` 中闭环；不靠文件名关联。
- core 只加通用能力；vendor/feature 差异放模块，禁止 if-else 地狱。
- 保持现有风格、构建方式和依赖管理方式。
- 新增依赖必须有用途说明，并同次更新构建/锁定文件。
- 新增、查询、修改、删除都按本细则；删除前确认无引用、无他人未提交内容。
- 修复缺陷：先复现或定位，再改；补回归测试；无测试框架时给出可复现命令。
- 临时任务也落登记目录；结束删除未入库草稿，不得留在根目录；需保留的交 lead 决定归档。
- 不写密钥、真实凭据、生产数据；示例使用占位符。
- 不提交构建产物、缓存、日志、大文件；由 `.gitignore` 覆盖。

### 5. 文档与状态

- 新文档默认 `draft`；完成 `AGENTS.d/workspace/rules/document.md` 的状态与写作自检后才改 `active`。
- 文档头必填 `status`、`owner`、`updated`；内容修改同次更新日期。
- 派生或替代旧文档：新文件写 `source: <旧路径>`。
- 被替代的活跃文档：写 `superseded_by: <新路径>`，状态改 `archived`。
- 已 `frozen` 的文档不可改；需要更新时新建 `_vNN` 文件并写 `source`。
- 文档只写当前有效结论；不复述 `AGENTS.md`；历史进 `archived`。
- 文档更新按 `AGENTS.d/workspace/rules/document.md`：编辑性直接改；内容性 `draft` 直接改、`active` 先出草案并交 review/human 确认后原位改；规范性交 lead/human，不自行改 `AGENTS.md`。
- 未确认的规则变更不执行，不据此迁移目录或批量改文件。
- 内容性/规范性变更写明旧行为、新行为、影响路径、迁移/回滚方式。
- 规则不再适用时标 `archived`，新规则写 `source`；不删除。
- 代码变更影响构建、使用、发布时，同次更新对应文档。

### 6. 验证

- 运行模块测试、构建、静态检查；记录命令和结果。
- 全量门禁：`python project/platform/tooling/validator/validate.py --root project/platform`；`cd project/platform/core && go test ./... && go build -o ../bin/ops-platform ./cmd/ops-platform`；`cd project/platform/core/shell && npm run build`。
- API/前端改动追加冒烟：`/healthz`、任务创建/查询、静态页 200。
- 无测试框架时至少做语法检查、导入/启动检查或最小可复现脚本。
- 检查 `git diff --check`；确认无生成物、大文件、密钥、未登记路径。
- 验证失败不得标 `active`，不得提交为完成。

### 7. 提交

- `git add <精确路径>`；只提交本任务文件。
- 提交前必须通过 `AGENTS.d/project/platform/spec/validation.md` 的全部门禁。
- 提交信息：`<type>(<scope>): <summary>`；scope 用 module/feature ID 或目录名。
- 重命名用 `git mv`；删除前检查引用；替代关系写入文档头。
- 不切换分支、不 merge、不 rebase、不 push，除非任务明确要求。
- 不执行 `push --force`、`reset --hard`、`clean -fd`。

## review 细则

### 1. 权限

- 全仓库只读；唯一可写路径：`outputs/output_agent/review/`。
- 不修改 `project/`、`AGENTS.d/`、`AGENTS.md`、`.gitignore`。
- 不执行 `git add|commit|push|merge|rebase|reset|clean`。
- 按 `AGENTS.d/workspace/rules/document.md` 的写作规则检查规则密度、重复和可执行性。
- 按 `AGENTS.d/requirements/method.md` 检查需求分类/单一来源；按 `change.md` 检查影响面；按 `diagnosis.md` 检查证据/回归。
- 发现问题写报告；不代改、不“顺手修复”。

### 2. 输入与范围

- 读 `AGENTS.md`、目标帽细则、变更 diff、相关 `active` 文档。
- 确认 review 范围：commit、工作区 diff 或明确文件列表；范围外不审。
- 需要运行验证时只执行只读命令；生成物写入 `outputs/output_agent/review/`。

### 3. 检查清单

- 路径：在 `AGENTS.md` §2.3 与 `AGENTS.d/agent/rules/roles.md` 登记；层级正确；无未登记目录。
- 平台模型：实体/feature ID 全局唯一；概念不建目录；命名空间只允许 `core/module/flow/extension/tooling`；无 core 污染。
- 契约：feature 的 backend/frontend/db/commands/queries/rules/checks 在 manifest `dimensions` 中闭环；表、query、command、workflow capability 可解析；workflow `id` 与 manifest `id` 一致。
- 命名：ASCII 小写；无空格、中文、状态词、阶段词、临时词；跨模块引用用全 ID，禁止裸名。
- 归属：写路径属于目标 agent；无越权；一个路径只有一个写 owner。
- 文档头：`status`、`owner`、`updated` 完整；可编辑文件的 `source`/`superseded_by` 一致。
- 人审：内容性/规范性文档变更必须有 `Human-Confirmed: yes` 或 `confirmed_by: human`；缺失为 blocker。
- 编辑性修订：确认无含义变化；有含义变化按内容性处理。
- 规则废弃：`archived` 且有替代关系；不删除、不复用文件名。
- 状态：`draft` 未被引用；`frozen` 未被修改；`archived` 文件名未被复用。
- 代码：改动最小；风格一致；无无关重构；错误和边界有处理。
- 验证：`AGENTS.d/project/platform/spec/validation.md` 全部门禁可复现；结果与声明一致；缺验证为 blocker。
- manifest：实体/工作流/扩展/支撑节点有 `00_manifest.json`；维度由父 manifest 声明；feature 维度映射完整；`active` feature 缺关键维度为 blocker。
- 安全：无密钥、真实凭据、生产数据；无大文件、缓存、生成物。
- Git：diff 只含任务文件；无无关输出；重命名保留历史。
- 仓库边界：无隐式嵌套仓库；无 `project/.git`。

### 4. 结论格式

- 每条问题标 `blocker|major|minor`，含 `路径:行`、原因、修复建议。
- blocker：越权、未登记路径、密钥、破坏历史、测试失败、状态违规、概念目录、feature ID 冲突、维度断链、core 污染。
- 无 blocker 不代表通过；major 未关闭不得标 `active` 或发布。
- 报告命名 `<topic>_review.md`，头部 `status: draft|active`、`owner: review`。
- 报告只作为评审记录，不是权威文档；不得替代 `AGENTS.d/` 中的方案。
- 通过时写明：审查范围、验证命令、未覆盖项。

### 5. 禁止

- 不批准 `draft` 作为 `active`；不批准未自检文档进入基线。
- 不代替 release 打 tag、改发布说明、执行冻结。
- 不以“看起来可以”作为结论；没有验证就写“未验证”。
- 不删除、覆盖他人评审报告；新结论另建文件并写 `source`。

## release 细则

### 1. 权限

- 写 `AGENTS.d/project/platform/release_<topic>.md`、`outputs/output_agent/release/`。
- `project/` 只读；需要改版本号、构建配置、发布脚本时，交 dev 执行。
- 唯一执行状态冻结和打 tag 的帽。
- 不执行 `push --force`、`reset --hard`、移动或删除已有 tag。
- 按 `AGENTS.d/workspace/rules/document.md` 的写作规则复核发布说明：只写事实、命令、结果，不写空话。
- 发布前按 `AGENTS.d/project/rules/change.md` 复核迁移/回滚；失败按 `diagnosis.md` 留证据。

### 2. 冻结前

- 确认发布目标：版本号、分支、commit、tag 名。
- `git status --short --branch` 必须干净；仅允许本发布任务文件。
- `AGENTS.d/project/platform/spec/validation.md` 全部门禁通过：validator、Go test/build、前端 build；有 API/前端改动时冒烟通过。
- 实体 manifest 完整；维度 `path/entry` 可解析；feature ID/维度映射无断链；无概念目录、无 core 污染。
- 纳入基线的文档必须为 `active`；`draft` 不进入基线。
- 内容性/规范性基线文档必须有 `confirmed_by: human` 或对应 human 确认记录；缺失不冻结。
- 冻结范围仅限 `AGENTS.d/project/platform/` 中登记纳入基线的文档；不冻结 `AGENTS.md`、agent 细则、`AGENTS.d/workspace/archive/rule_history.md`。
- 无未登记路径、密钥、大文件、构建产物；`outputs/` 中间产物不入发布 commit。
- 写 `AGENTS.d/project/platform/release_<topic>.md`，状态 `draft`，含：版本、tag 名、变更、验证、已知问题、回滚方案；不写自身 commit hash。

### 3. 冻结与打 tag

1. 将纳入基线的文档 `status` 改为 `frozen`，更新 `updated`；只改元数据，不改正文。
2. 将发布说明改为 `frozen`，复核 diff。
3. 精确 `git add` 发布相关文件；提交信息 `release(<scope>): <version>`。
4. 创建 annotated tag：`git tag -a v<MAJOR>.<MINOR>.<PATCH> -m "<version>"`。
5. 确认 tag 指向含 `frozen` 状态的 commit；tag annotation 记录版本与发布摘要；commit hash 通过 tag 查询。
6. 冻结后文件只读；commit hash 用 `git rev-parse <tag>^{commit}` 查询，不回写 frozen 文件。

- 版本号只用于 tag 和发布说明，不进入目录名或普通文件名。
- 需要修订已冻结内容：新建 `_vNN` 文件或新 topic，写 `source`，重新走评审和冻结。

### 4. 回滚

- 用 `git revert <commit>` 生成反向提交；禁止 `reset --hard` 或改写公共历史。
- 回滚后新建 `AGENTS.d/project/platform/release_<topic>_vNN.md`（写 `source`）记录原因和新状态；不回改 frozen 发布说明。
- 保留原 tag 和发布说明，不删除历史证据。

### 5. 禁止

- 不把 `outputs/` 中间产物、缓存、日志打进发布 commit。
- 不在冻结后修改已 tag 的文件；不覆盖他人发布。
- 不未经 human 确认删除 tag、强制推送、改写发布历史。
