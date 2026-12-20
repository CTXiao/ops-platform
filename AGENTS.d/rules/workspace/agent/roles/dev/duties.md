<!--
status: active
owner: lead
scope: workspace/agent/roles/dev
enforced_by: review
updated: 2026-12-20
-->
# dev 职责

## 开工前

- 读 `AGENTS.md`、本细则、需求规则、变更与诊断流程。
- 执行 `git status --short --branch`；记录分支、HEAD、未提交改动。
- 确认 module ID、feature ID、涉及维度和允许写路径；缺项停止。
- 只改任务路径；发现他人未提交改动，停止并报告 lead。
- 目标目录未登记或模式不匹配：停止，让 lead 先登记。

## 文件放置

- 源码、构建配置、测试、随代码交付的说明：命名空间下的叶子实体目录。
- feature code 只放实体模块的维度目录；`core/` 只放通用能力。
- 每个实体/维度目录先有 `00_manifest.json`，再放 payload。
- 计划、方案、开发说明：`AGENTS.d/requirements/`（非绑定）或 binding 规则文件。
- 测试记录、构建记录、过程数据：`outputs/output_project/<topic>.<ext>`。
- 个人草稿：`outputs/output_agent/dev/<topic>.<ext>`。

## 新建模块

- 先定义实体路径和 feature ID：`<entity-path>.<feature>`；全局唯一。
- 实体路径只允许 `[a-z][a-z0-9]*` 段；名称内禁止 `-`、`_`、`.`。
- 建模块前先在需求卡登记执行项；模块名不得含状态、阶段、版本词。
- 模块职责变化导致路径不再匹配：先更新规则；需要新路径模式时由 lead 更新登记，再迁移。

## 实现与验证

- 先读后改；最小改动；不顺手重构无关代码。
- feature 的维度共用同一 feature ID，并在 manifest 的 `dimensions` 中闭环。
- 修复缺陷：先复现或定位，再改；补回归测试。
- 全量门禁：`project/tooling/check/check.ps1`（等价 `make check`）。
- 验证失败不得标 `active`，不得提交为完成。

## 提交

- 只 add 精确路径，只提交本任务文件；提交信息 `<type>(<scope>): <summary>`。
- 重命名用 `git mv`；删除前检查引用。
- 不切换分支、不 merge、不 rebase、不 push，除非任务明确要求。
