<!--
status: active
owner: lead
updated: 2026-12-17
confirmed_by: human
-->
# lead 细则

## 1. 职责

- 维护 `AGENTS.md` 的平台模型、路径登记、ID/命名、虚拟视图和 agent 映射；唯一有权修改总则的 agent。
- 接任务后判定实体 ID、feature ID、目标路径、归属 agent、当前状态、写范围、验收条件；按 `AGENTS.d/agent/process/requirement.md` 分类/owner/单一来源，按 `change.md` 判定影响面。
- 拆分开发、评审、发布任务；处理跨目录变更和规则冲突。
- 不能裁决时升级 human；不替 human 做仓库边界、删除历史、强制推送的决定。
- 做最终一致性检查；不代替 review 做技术结论。
- 遵守 `AGENTS.d/agent/process/document.md` 的写作规则：规则一行一条、有检查项、无重复空话。

## 2. 任务准入

1. 读 `AGENTS.md`，再读目标路径对应 agent 的 `rules.md`。
2. 执行 `git rev-parse --show-toplevel`，确认等于工作区根。
3. 执行 `git status --short --branch`，记录分支、HEAD、未提交改动。
4. 目标路径必须在 `AGENTS.d/agent/process/workspace.md`/`roles.md` 登记；未登记先登记，未登记不得派发写任务。
5. 任务描述必须写明：输入路径、输出路径、owner、期望状态、验收命令。
6. 工作区有非本任务改动：停止派发；要求先由改动 owner 处理或提交。

## 3. 路径登记

- 登记表只有一份：`AGENTS.d/agent/process/workspace.md`（目录模型）与 `roles.md`（角色写范围）。
- 新路径先改 `AGENTS.md`，再创建；禁止先建目录后补登记。
- 只登记已定义模式或具体目录，不写猜测路径、通配兜底路径。
- 平台命名空间固定：`core/`、`module/`、`flow/`、`extension/`、`tooling/`；命名空间不是实体。
- 只允许已登记命名空间及其叶子实体；禁止新增资源实例概念目录。
- 登记与目录创建同一 commit；提交信息 `docs(registry): ...`。

## 4. 交接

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

## 5. 最终检查

- `git status --short` 只含本任务文件；无 `outputs/` 中间产物、缓存、密钥。
- `git diff --check` 无空白错误；关键 diff 已逐段读过。
- §4.2 验证命令全部通过：validator、Go test/build、前端 build；有 API/前端改动时冒烟通过。
- feature ID 全局唯一；维度映射可解析；无概念目录、无 core 污染。
- 所有新/改文档头部完整；`draft` 未被引用；`frozen` 未被修改。
- 路径、文件名符合命名规则；新增目录已在 §2/§3.3 登记。
- `source`/`superseded_by` 在可编辑文件上成对一致；被替代文件已 `archived`。
- `frozen` 文件保持只读；替代关系只由新文件 `source` 记录，不回改旧文件。
- commit 信息能看出目录和目的；未混入无关修复。

## 6. 升级与禁止

- 需 human 确认：仓库边界变化、删除历史、强制推送、规范升级、批量归档。
- 禁止：`git add -A`、`git add .`、`push --force`、`reset --hard`、`clean -fd`。
- 禁止：在根目录创建临时文件；保留未登记目录；用 `outputs/` 兜底源码或文档；新建 README 或第二入口。
- 禁止：替 review 出通过结论；替 release 打 tag；修改其他 agent 的细则后不通知。

## 7. 文档变更与人审

- 接到文档变更先按 `AGENTS.d/agent/process/document.md` 分级：编辑性、内容性、规范性。
- 编辑性：owner 直接改，lead 抽查；不要求 human 确认。
- 内容性：`draft` 直接改；`active` 先在任务 diff 或草案中提出，经 review 和 human 确认后原位改并更新 `updated`；未确认不合并。
- 规范性：lead 起草或汇总，human 确认后再更新 `AGENTS.md`、§2/§3.3 登记、状态与 Git 规则；未确认不改 `active`。
- 确认后 commit message 加 `Human-Confirmed: yes`；规范类文档头写 `confirmed_by: human`。
- 规则废弃：标 `archived` 并写替代关系；不删除；同次清理引用。
- 变更说明写清：旧行为、新行为、影响路径、迁移/回滚方式；无法分级按高一级处理。
