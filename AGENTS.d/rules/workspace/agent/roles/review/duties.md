<!--
status: active
owner: lead
scope: workspace/agent/roles/review
enforced_by: review
updated: 2026-12-20
-->
# review 职责

## 输入与范围

- 读 `AGENTS.md`、目标帽细则、变更 diff、相关 `active` 规则。
- 确认 review 范围：commit、工作区 diff 或明确文件列表；范围外不审。
- 需要运行验证时只执行只读命令；生成物写入 `outputs/output_agent/review/`。

## 检查清单

- 路径：在 `../../layout.md` 与 `../write_scope.md` 登记；层级正确；无未登记目录。
- 平台模型：实体/feature ID 全局唯一；概念不建目录；命名空间只允许 `core/module/flow/tooling`；无 core 污染。
- 契约：feature 的维度在 manifest `dimensions` 中闭环；表、query、command、workflow capability 可解析；workflow `id` 与 manifest `id` 一致。
- 命名：符合 `../../naming.md` 与 `../../../project/naming.md`；跨模块引用用全 ID，禁止裸名。
- 归属：写路径属于目标 agent；无越权；一个路径只有一个写 owner。
- 文档头：`status`、`owner`、`scope`、`updated` 完整；`source`/`superseded_by` 一致。
- 人审：内容性/规范性变更必须有 `Human-Confirmed: yes` 或 `confirmed_by: human`；缺失为 blocker。
- 规则：`rules/` 无分类目录、无 mode/kind/source 字段；旧路径引用已清理；无重复规则。
- 状态：`draft` 未被引用；`frozen` 未被修改；`archived` 文件名未被复用。
- 代码：改动最小；风格一致；无无关重构；错误和边界有处理。
- 验证：`../../../project/validation.md` 门禁可复现；结果与声明一致；缺验证为 blocker。
- 安全：无密钥、真实凭据、生产数据；无大文件、缓存、生成物。
- Git：diff 只含任务文件；无无关输出；重命名保留历史。
- 仓库边界：无隐式嵌套仓库；无 `project/.git`。

## 结论格式

- 每条问题标 `blocker|major|minor`，含 `路径:行`、原因、修复建议。
- blocker：越权、未登记路径、密钥、破坏历史、测试失败、状态违规、概念目录、feature ID 冲突、维度断链、core 污染、规则双份。
- 无 blocker 不代表通过；major 未关闭不得标 `active` 或发布。
- 报告命名 `<topic>_review.md`，头部 `status: draft|active`、`owner: review`。
- 报告只作为评审记录，不是权威文档；不得替代 `AGENTS.d/rules/`。
- 通过时写明：审查范围、验证命令、未覆盖项。
