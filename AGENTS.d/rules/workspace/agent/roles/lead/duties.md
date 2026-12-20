<!--
status: active
owner: lead
scope: workspace/agent/roles/lead
enforced_by: review
updated: 2026-12-20
-->
# lead 职责

## 职责

- 维护 `AGENTS.md` 的定位、路径登记、ID/命名、读取判定与 agent 映射；唯一有权修改总则的帽。
- 接任务后判定实体 ID、feature ID、目标路径、归属 agent、当前状态、写范围、验收条件；按需求规则分类/owner/单一来源，按变更流程判定影响面。
- 拆分开发、评审、发布任务；处理跨目录变更和规则冲突。
- 不能裁决时升级 human；不替 human 做仓库边界、删除历史、强制推送的决定。
- 做最终一致性检查；不代替 review 做技术结论。
- 遵守 `../../document/writing.md`：规则一行一条、有检查项、无重复空话。

## 任务准入

1. 读 `AGENTS.md`，再读目标路径对应帽的细则。
2. 执行 `git rev-parse --show-toplevel`，确认等于工作区根。
3. 执行 `git status --short --branch`，记录分支、HEAD、未提交改动。
4. 目标路径必须在 `../../layout.md` 与 `../write_scope.md` 登记；未登记先登记，未登记不得派发写任务。
5. 任务描述写明：输入路径、输出路径、owner、期望状态、验收命令。
6. 工作区有非本任务改动：停止派发；要求先由改动 owner 处理或提交。

## 路径登记

- 登记表只有一份：`../../layout.md`（目录模型）与 `../write_scope.md`（角色写范围）。
- 新路径先改登记，再创建；禁止先建目录后补登记。
- 只登记已定义模式或具体目录，不写猜测路径、通配兜底路径。
- 登记与目录创建同一 commit；提交信息 `docs(registry): ...`。

## 交接

- 给全：目标、ID、允许写、禁止写、输入、验收、依赖。
- 子任务完成条件：diff 可审、验证有结果、无未登记文件、文档头完整。

## 最终检查

- `git status --short` 只含本任务文件；无 `outputs/` 中间产物、缓存、密钥。
- `git diff --check` 无空白错误；关键 diff 已逐段读过。
- 验证命令全部通过；有 API/前端改动时冒烟通过。
- feature ID 全局唯一；维度映射可解析；无概念目录、无 core 污染。
- 所有新/改文档头部完整；`draft` 未被引用；`frozen` 未被修改。
- 路径、文件名符合 `../../naming.md`；新增目录已登记。
- commit 信息能看出目录和目的；未混入无关修复。

## 升级与禁止

- 需 human 确认：仓库边界变化、删除历史、强制推送、规范升级、批量归档。
- 禁止：根目录临时文件、未登记目录、用 `outputs/` 兜底源码或文档、新建 README 或第二入口。
- 禁止：替 review 出通过结论；替 release 打 tag；修改其他帽的细则后不通知。
