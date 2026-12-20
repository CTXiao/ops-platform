<!--
status: active
owner: lead
scope: workspace
enforced_by: review
updated: 2026-12-20
-->
# 目录与放置

## 工作区根

- 工作区根 = `AGENTS.md` 所在目录；唯一 Git 根 = 工作区根；禁止子仓库与嵌套 `.git`。
- 根目录只允许：`AGENTS.md`、`.gitignore`、`.git/`、`.agents/`、`AGENTS.d/`、`project/`、`outputs/`。
- `AGENTS.md` 是唯一入口；禁止新建 README、索引、第二入口。

## AGENTS.d

- `AGENTS.d/` 只保留两个维度：`requirements/`（非绑定输入）与 `rules/`（绑定规则）。
- `rules/` 下每个目录都是 scope；目录内直接放置的每个 `.md` 是该 scope 的规则；子目录是子 scope，不递归读取。
- `rules/workspace/` 是公共根，不扁平化；`rules/` 本身不放规则文件。
- 非绑定的背景、方案、备选、历史、理由放 `requirements/`；规则放 `rules/`。
- `rules/workspace/project/` 与 `project/` 目录 1:1：规则目录只用工程目录名（`core/`、`module/`、`flow/`、`tooling/` 等），不建 `structure/`、`execution/`、`access/` 等分类层。
- `project` 根级规则直接放 `rules/workspace/project/*.md`；新增/删除 project 目录不需要维护子目录清单，路径由工程目录直接推导。
- 具体 payload 文件的规则用同名 `.md`（`commands/ipmi.yaml` → `commands/ipmi.md`）。
- `project` 镜像目录即使暂无规则也必须存在，用 `.gitkeep` 占位；`.gitkeep` 不是规则。
- `consistency.py` 双向校验镜像：project 目录缺 scope 或 scope 无对应目录都失败。
- 其他 scope 只在实际使用时创建，不建空目录；归档目录 `_archive/` 按需创建。
- 不建 `contract/`、`method/`、`design/`、`misc/`、`other/`、`shared/` 等分类目录。

## project

- `project/` 是唯一项目事实；根固定为 `core/`、`module/`、`flow/`、`tooling/`、`conf/`、`data/`、`bin/`、`00_manifest.json`、`Makefile`。
- 类型命名空间固定：`core/`、`module/`、`flow/`、`tooling/`；命名空间不是实体，不放 manifest 与实现。
- 每个实体先有 `00_manifest.json`，再放 payload；维度由父 manifest 的 `dimensions` 声明。
- 根目录、`AGENTS.d/` 根、`outputs/` 根、`project/` 根不放散文件；临时产物放 `outputs/`。

## 登记

- 新路径先登记本文件（目录模型）与 `rules/workspace/agent/roles/write_scope.md`（写范围），再创建。
- 只登记已定义模式或具体目录，不写猜测路径、通配兜底路径。
- 登记与目录创建同一 commit；提交信息 `docs(registry): ...`。
