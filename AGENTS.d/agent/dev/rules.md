<!--
status: active
owner: dev
updated: 2026-12-17
confirmed_by: human
-->
# dev 细则

## 1. 开工前

- 读 `AGENTS.md`、本细则、`AGENTS.d/agent/process/requirement.md`、`change.md`、`diagnosis.md` 中与任务相关的部分。
- 执行 `git status --short --branch`；记录分支、HEAD、未提交改动。
- 先确认 module ID、feature ID、涉及维度和允许写路径；缺项停止。
- 只改任务路径；发现他人未提交改动，停止并报告 lead。
- 遵守 `AGENTS.d/agent/process/document.md` 的写作规则：只写必要代码/文档，不写无法验证的说明。
- 目标目录未登记或模式不匹配：停止，让 lead 先登记。

## 2. 文件放置

- 源码、构建配置、测试、随代码交付的说明：命名空间下的叶子实体目录（`core/`、`module/`、`flow/`、`extension/`、`tooling/`）。
- feature code 只放实体模块的维度目录；`core/` 只放通用能力，不写 vendor/feature 分支。
- 每个实体/维度目录先有 `00_manifest.json`，再放 payload。
- 初始化、计划、方案、开发说明：`AGENTS.d/project/platform/design/`。
- 测试记录、构建记录、过程数据：`outputs/output_project/<topic>.<ext>`。
- 个人草稿、临时分析：`outputs/output_agent/dev/<topic>.<ext>`。
- 根目录、`AGENTS.d/` 根、`outputs/` 根、`project/` 根不放散文件。
- `project/` 根只允许模块目录和构建入口文件；入口文件按语言惯例命名。

## 3. 新建模块

- 先定义实体路径和 feature ID：`<entity-path>.<feature>`；全局唯一。
- 实体路径只允许 `[a-z][a-z0-9]*` 段；名称内禁止 `-`、`_`、`.`。
- 模块目录使用固定命名空间 `core/|module/|flow/|extension/|tooling/`；不得新增未登记命名空间。
- 建模块前先写方案到 `AGENTS.d/project/platform/design/`，状态 `draft`，写明职责和边界；同次在对应需求卡的 `## 执行项` 登记条目。
- 模块内按语言惯例组织 `src`、`test`、`config`；不得在模块外新建未登记目录。
- 模块名不得含 `new|final|temp|draft|v1|v2` 等状态、阶段、版本词。
- 模块职责变化导致路径不再匹配：先更新文档；需要新路径模式时由 lead 更新 `AGENTS.md`，再迁移。

## 4. 实现规则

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

## 5. 文档与状态

- 新文档默认 `draft`；完成 `AGENTS.d/agent/process/document.md` 的状态与写作自检后才改 `active`。
- 文档头必填 `status`、`owner`、`updated`；内容修改同次更新日期。
- 派生或替代旧文档：新文件写 `source: <旧路径>`。
- 被替代的活跃文档：写 `superseded_by: <新路径>`，状态改 `archived`。
- 已 `frozen` 的文档不可改；需要更新时新建 `_vNN` 文件并写 `source`。
- 文档只写当前有效结论；不复述 `AGENTS.md`；历史进 `archived`。
- 文档更新按 `AGENTS.d/agent/process/document.md`：编辑性直接改；内容性 `draft` 直接改、`active` 先出草案并交 review/human 确认后原位改；规范性交 lead/human，不自行改 `AGENTS.md`。
- 未确认的规则变更不执行，不据此迁移目录或批量改文件。
- 内容性/规范性变更写明旧行为、新行为、影响路径、迁移/回滚方式。
- 规则不再适用时标 `archived`，新规则写 `source`；不删除。
- 代码变更影响构建、使用、发布时，同次更新对应文档。

## 6. 验证

- 运行模块测试、构建、静态检查；记录命令和结果。
- 全量门禁：`python project/platform/tooling/validator/validate.py --root project/platform`；`cd project/platform/core && go test ./... && go build -o ../bin/ops-platform ./cmd/ops-platform`；`cd project/platform/core/shell && npm run build`。
- API/前端改动追加冒烟：`/healthz`、任务创建/查询、静态页 200。
- 无测试框架时至少做语法检查、导入/启动检查或最小可复现脚本。
- 检查 `git diff --check`；确认无生成物、大文件、密钥、未登记路径。
- 验证失败不得标 `active`，不得提交为完成。

## 7. 提交

- `git add <精确路径>`；只提交本任务文件。
- 提交前必须通过 `AGENTS.d/project/platform/spec/validation.md` 的全部门禁。
- 提交信息：`<type>(<scope>): <summary>`；scope 用 module/feature ID 或目录名。
- 重命名用 `git mv`；删除前检查引用；替代关系写入文档头。
- 不切换分支、不 merge、不 rebase、不 push，除非任务明确要求。
- 不执行 `push --force`、`reset --hard`、`clean -fd`。
