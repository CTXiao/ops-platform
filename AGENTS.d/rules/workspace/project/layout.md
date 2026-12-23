<!--
status: active
owner: lead
scope: workspace/project
enforced_by: review
updated: 2026-12-22
-->
# project 结构

- `project/` 是唯一项目事实；目标根固定为 `core/`、`modules/`、`orchestrations/`、`packages/`、`docs/`，运行目录固定为 `conf/`、`data/`、`dist/`（生成物），根文件固定为 `platform.json`、`Makefile`、`go.mod`、`go.sum`。
- `module/`、`flow/` 已迁入 V5 根，`tooling/` 已删除，禁止再建。
- 有 `module.json` 的目录是节点；无 `module.json` 的目录是纯分组，只放子目录与 `.gitkeep`；`core/` 是分层目录，不受纯分组限制，允许 `go.mod`、`go.sum`、`main.go`、`api/`、`internal/`、`frontend/`、`docs/`、`tests/`。
- `modules/` 用 `children/` 递归，层级不限，超过 3 层告警；`orchestrations/` 放 context group 与其 `children/` 编排包；`packages/` 只放外部导入包。
- 模块内固定目录为 `api/`、`backend/`、`frontend/`、`db/`、`rules/`、`commands/`、`config/`、`tests/`、`docs/`、`children/`；没有的层不建空目录。
- 禁止新增 `submodules/`、`contracts/`、`parsers/`、`workflows/` 等并行目录；解析逻辑随 `commands/` 或 backend。
- `core/` 按功能分层，不递归，不写厂商命令、场景 workflow、业务页面。
- `data/`、`dist/`、`conf/` 是运行目录，不是包；`conf/` 放启用清单与本地配置，`dist/` 放单目录产物，`data/` 只放运行时数据。
- `project/docs/` 是项目总手册与生成索引；模块 `docs/` 是模块手册；两者不复制 rules 正文。
- 平台版本以 `platform.json` 为准；旧 `00_manifest.json` 已清零（B27），新节点只写 `module.json`。
- 新增编排 context 必须先做全局 ID 冲突检查，避免与模块命名空间重名。
- 规则 scope 与 `project/` 目录 1:1：`project/` 下每个工程目录都必须有同名规则目录，并在其中放至少一个 `.md`。
- 目录暂时没有规则时，也必须放占位规则文件（仅卡头 + 一句“暂无增量规则”），不得留空目录。
- 占位规则必须在目录出现规则时同次替换，不得长期空置。
- `project/` 根禁止散文件；除 `platform.json`、`Makefile`、`go.mod`、`go.sum` 外不得新增根文件。
- 新增根目录需 lead 批准，并同次更新本文件与读取判定。
- 旧根、旧规则与旧工具已删除；禁止以“迁移”为由重新引入。
- `frontend/` 只放 `ui.yaml` 与受控 Vue 片段；禁止新增 `frontend/index.md`，存量 6 个按 072 清零，`ui.yaml` 存在时不得保留 `index.md`。
- `frontend/ui.yaml` 是 UI 声明，不承载领域模型；领域事实仍以 `module.json` 为准。
- `docs/` 可选；只写不可从 manifest/rules 推导的人读内容；没有内容不建目录。
- `config/`、`commands/` 与前端独立；前端不直接读取模块文件。
