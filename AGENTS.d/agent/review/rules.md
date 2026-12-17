<!--
status: active
owner: review
updated: 2026-12-17
confirmed_by: human
-->
# review 细则

## 1. 权限

- 全仓库只读；唯一可写路径：`outputs/output_agent/review/`。
- 不修改 `project/`、`AGENTS.d/`、`AGENTS.md`、`.gitignore`。
- 不执行 `git add|commit|push|merge|rebase|reset|clean`。
- 按 `AGENTS.d/agent/process/document.md` 的写作规则检查规则密度、重复和可执行性。
- 按 `AGENTS.d/agent/process/requirement.md` 检查需求分类/单一来源；按 `change.md` 检查影响面；按 `diagnosis.md` 检查证据/回归。
- 发现问题写报告；不代改、不“顺手修复”。

## 2. 输入与范围

- 读 `AGENTS.md`、目标 agent 细则、变更 diff、相关 `active` 文档。
- 确认 review 范围：commit、工作区 diff 或明确文件列表；范围外不审。
- 需要运行验证时只执行只读命令；生成物写入 `outputs/output_agent/review/`。

## 3. 检查清单

- 路径：在 `AGENTS.d/agent/process/workspace.md`/`roles.md` 登记；层级正确；无未登记目录。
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

## 4. 结论格式

- 每条问题标 `blocker|major|minor`，含 `路径:行`、原因、修复建议。
- blocker：越权、未登记路径、密钥、破坏历史、测试失败、状态违规、概念目录、feature ID 冲突、维度断链、core 污染。
- 无 blocker 不代表通过；major 未关闭不得标 `active` 或发布。
- 报告命名 `<topic>_review.md`，头部 `status: draft|active`、`owner: review`。
- 报告只作为评审记录，不是权威文档；不得替代 `AGENTS.d/` 中的方案。
- 通过时写明：审查范围、验证命令、未覆盖项。

## 5. 禁止

- 不批准 `draft` 作为 `active`；不批准未自检文档进入基线。
- 不代替 release 打 tag、改发布说明、执行冻结。
- 不以“看起来可以”作为结论；没有验证就写“未验证”。
- 不删除、覆盖他人评审报告；新结论另建文件并写 `source`。
