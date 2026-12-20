<!--
status: done
owner: lead
batch: B29
labels: governance,rules
priority: p1
hats: lead
actions: design,migrate,verify
targets: workspace,project
updated: 2026-12-20
depends: —
scope: AGENTS.d/rules/**, AGENTS.d/requirements/**
source: human 2026-12-20：把 rules 中 project 根规则文件对应到合适目录（ai.md -> core/ai）
design: —
decisions: —
-->

# project 规则按 subject 下移

## 背景与原始要求

### 原始表述

- “现在应该把rules中project目录下的文件对应到合适的目录中了，比如：rules\workspace\project\ai.md应该是rules\workspace\project\core\ai目录下的。rules\workspace\project\下的其他rule文件，你自己分析一下。检查并分析思考。”

### 背景

- 043 只解决目录镜像，`project/` 根下仍平铺 10 个 `.md`；目录可见了，但规则没有跟 subject 走。
- 规则作用域是“目录 + 后代”；平铺在 project 根等于声明所有规则都约束 module/flow，语义过宽。

## 判定方法

- 规则放“被约束代码的最近共同祖先”：只约束一个子系统 → 该子系统目录；约束所有实体 → project 根。
- 一个文件混合多个 subject 时拆分，拆完各自落位；不复制、不保留双份。
- 放根的门槛：规则必须对 core、module、flow 全部成立；只对部分成立就下移。

## 结论

| 原文件 | 目标 | 理由 |
|---|---|---|
| `ai.md` | `core/ai/ai.md` | 只约束 AI 子系统；接口与实现都在 core/ai |
| `architecture.md` | `core/architecture.md` | Go 单二进制、SQLite、Vue、SSE 是 core 的栈；module 是 Python payload，flow 是 YAML |
| `auth.md` | `core/api/auth.md` | 认证中间件在 core/api；其他模块不自建登录/会话 |
| `task.md` | 拆 `core/runtime/task.md`（模型/状态/事件字段）、`core/api/task.md`（SSE/轮询）、`core/shell/task.md`（进度展示） | 一个契约横跨三层；按实现层拆，避免放根过宽 |
| `association.md` | 拆 `core/store/association.md`（asset 实例模型）、`module/storage.md`（模块不建私有存储/关联表） | 实例模型归 store；模块边界归 module |
| `scaffold.md` | `tooling/scaffold/scaffold.md` | 工具使用规则归工具目录；根规则只保留“新建实体必须用 scaffold” |
| `manifest.md` | 留在 project 根 | 所有实体作者都要读；没有单一子系统归属 |
| `validation.md` | 留在 project 根 | 门禁约束所有代码与提交；不属于 tooling 子树 |
| `layout.md` | 留在 project 根 | 约束整个 project 目录与命名空间 |
| `naming.md` | 留在 project 根 | 约束所有实体/feature/维度命名 |
| `flow/workflow.md` | 留在 flow | 只约束 flow 树，已正确 |

## 规则影响

- 移动 `ai.md`、`architecture.md`、`auth.md`、`scaffold.md`。
- 拆分 `task.md`、`association.md`；原文件删除。
- 更新 `manifest.md`、`principles.md`、007/013 卡引用与 scaffold 内部路径。

## 读取判定

- 改 `project/core/<x>` → 读 `rules/workspace/project/core/<x>/` 与祖先链；改模块 → 读 `module/` 规则；改 flow → 读 `flow/`。
- hats：lead；动作：规则迁移。

## 验收

1. `core/ai`、`core/api`、`core/runtime`、`core/shell`、`core/store`、`module/`、`tooling/scaffold/` 下有对应规则文件。
2. project 根只剩 `layout.md`、`naming.md`、`manifest.md`、`validation.md` 四份跨模块规则。
3. 原 `ai.md`、`architecture.md`、`auth.md`、`task.md`、`association.md`、`scaffold.md` 不再存在于 project 根。
4. 引用全部更新；`consistency.py` 镜像校验与 rules scope 校验通过；`check.ps1` 全绿。

## 执行项

- [x] 下移 ai/architecture/auth/scaffold | owner=lead | 状态=done | 验收=四个文件在对应子系统目录且 scope 头正确
- [x] 拆分 task 为 runtime/api/shell | owner=lead | 状态=done | 验收=三层各有规则、无根 task.md
- [x] 拆分 association 为 store/module | owner=lead | 状态=done | 验收=实例模型在 store、模块边界在 module、无根 association.md
- [x] 更新引用并跑门禁 | owner=lead | 状态=done | 验收=consistency 与 check.ps1 通过

## 证据

- project 根只余 `layout.md`、`naming.md`、`manifest.md`、`validation.md`。
- 子系统规则：core/architecture、core/ai/ai、core/api/auth+task、core/runtime/task、core/shell/task、core/store/association、module/storage、flow/workflow、tooling/scaffold/scaffold。
- `consistency.py` → `OK requirements=5 archived=40 ...`；`check.ps1` 全量 → `[check] ok`。

## 未决

- `architecture.md` 是否进一步按 core 子目录拆分：当前保留 core 根一份，避免重复。
