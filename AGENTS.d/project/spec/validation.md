<!--
status: active
owner: lead
updated: 2026-12-17
source: AGENTS.d/project/archive/v4_landing_plan.md
-->
# 校验器与 CI

> 工具/门禁指南，不是平台不变量；平台不变量见 `manifest.md`、`naming.md`、`workflow.md`、`ai.md`。

## 运行

```bash
# 一键（Windows）
project/tooling/check/check.ps1

# 一键（Linux/macOS）
project/tooling/check/check.sh

# 等价备选（装有 make 时）
cd project && make check

# 分步
python project/tooling/validator/validate.py --root project
python -m unittest discover -s project/tooling/validator -p "test_*.py"
```

## 检查内容

| 面 | 检查 |
|---|---|
| 结构 | JSON Schema 校验 `00_manifest.json` 与 `workflow.yaml`；未知字段直接失败 |
| 根与节点 | 实体/工作流/扩展/支撑节点有 `00_manifest.json`；`path`/`id`/`parent` 一致 |
| 命名空间 | 只允许 `core/module/flow/extension/tooling` 及其登记 context |
| 命名 | 路径段单 token；feature 名单 token；含 `-`/`_`/`.` 直接失败 |
| feature | ID 全局唯一；`dimensions` 在本节点声明；`mode`/`progress` 合法 |
| 维度 | 父 manifest 的 `dimensions.path` 目录存在；`entry` 指向文件存在 |
| module | `responsibilities` 必填；active 模块必须有 feature 或子模块 |
| workflow | `id` 必须等于 manifest `id`；DAG 无环；capability 可解析；destructive 必须 confirm |
| 契约 | feature 的 `inputs/outputs/config/secrets/permissions/audit` 必须是数组；`secrets` 只允许 `vault://`、`env://`、`secret://`、`ref://` |
| applicability | `strength` 合法；strong 必须至少一个维度 |
| 文档引用 | 行内代码路径（`AGENTS.d/`、`project/`、`.agents/`、`AGENTS.md`）存在；`§` 章节号在 `AGENTS.md` 中存在 |

结构由 `schema/node_manifest.schema.json`、`schema/workflow.schema.json` 定义；`additionalProperties: false`，拼错或残留字段（如 `dimensions_order`）直接失败。
行内路径与 `§` 检查覆盖 `AGENTS.md`、治理文档（agent/workspace/decisions、spec、design）与 `.agents/skills/*/SKILL.md`；需求卡内路径、归档与决策表历史行不检查。
语义（ID、父子、feature/维度闭环、DAG）由 `validate.py` 检查，两者不重复定义。

输出 `--json` 供 CI 采集；退出码 0 通过，1 失败。
- 依赖：`pip install -r tooling/validator/requirements.txt`（PyYAML、jsonschema）。

## CI 顺序

1. `project/tooling/check/check.ps1` 或 `check.sh`（validator + validator 单测 + consistency + Go test/build + 前端 build + `git diff --check`）。
2. 有 API/前端改动：追加冒烟 `/healthz`、任务创建/查询、静态页 200。
3. 有实体/feature/维度改动：确认实体 manifest 齐全、ID 唯一、维度 `path/entry` 可解析。
4. 发布时只复制 `project/` 到目标目录。
