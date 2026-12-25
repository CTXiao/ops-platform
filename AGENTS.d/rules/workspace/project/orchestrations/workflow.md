<!--
status: active
owner: lead
scope: workspace/project/orchestrations
enforced_by: review
updated: 2026-12-25
confirmed_by: human
-->
# 编排包与 workflow

- 顶层跨域编排落 `orchestrations/<context>/children/<name>/`；`<context>` 是 `type: group` 的模块，位于 `orchestrations/<context>/module.json`，编排包 `parent` 指向它。
- context ID 全局唯一；与 `modules/` 下 group 冲突时使用独立 context 名（如 `cloudflow`）。
- 每个编排包必须有 `module.json`，`type: orchestration`，`entries.workflow` 指向本目录 YAML。
- 迁移窗口内旧 `flow/<context>/<entity>/` 继续有效，不新增；B27 前删除。
- 不使用独立 `workflows/` 容器；workflow 是编排包内容，不是包类型。

## workflow 必填字段

| 字段 | 说明 |
|---|---|
| `schema_version` | 固定 `1.0` |
| `id` | 必须等于编排包模块 ID |
| `title` | 名称 |
| `category` / `category_title` / `category_order` | 声明分类，builder 全局校验 |
| `subject_types` | 适用对象类型数组；不限定写 `[]` |
| `action_scope` | 使用场景：`onboarding`（指挥台接维/更新）或 `project`（项目内作业） |
| `inputs` | 输入参数数组 |
| `steps` | DAG 步骤数组 |
| `outputs` | 输出页面或结果结构 |

## 步骤字段

| 字段 | 必填 | 说明 |
|---|---|---|
| `id` | 是 | workflow 内唯一 |
| `title` | 是 | 步骤名 |
| `function` | 是（与 capability 二选一） | 功能 ID，如 `server.bmc.collect` |
| `capability` | legacy | 旧能力 ID；新编排使用 function |
| `group` | 否 | 展示分组，如 `S2 采集`；不参与状态机 |
| `inputs` | 否 | 输入映射：`${inputs.x}` 或 `${steps.<id>.outputs.<name>}` |
| `mode` | 否 | 默认继承能力 |
| `depends_on` | 否 | 前置步骤 ID 数组 |
| `confirm` | 否 | 是否人工确认后执行 |
| `destructive` | 否 | 高危操作必须 `confirm: true` |
| `outputs` | 否 | 输出变量名数组 |

## 约束

- workflow `id` 必须与编排包 `module.json` 的 `id` 完全一致。
- 步骤 ID 唯一；依赖必须存在；DAG 不允许环。
- 引用能力必须已注册；匹配不到适配器时明确失败，不猜命令。
- `destructive: true` 必须 `confirm: true`。
- workflow 只编排、传参、聚合、展示；不实现采集与动作。
- 功能是独立原子；同一功能可被多条编排引用，也可单独调用；工作流只连接输入输出。
- `inputs` 引用必须存在且来自流程输入或上游步骤输出；悬空引用构建失败。
- 运行器异步调度 DAG：依赖已满足的 function 节点可并发执行，多个独立编排运行之间也可并发；confirm 节点必须显式 `confirm: true` 才执行。
- 接维运行由项目接入配置与模块 `extension.access.collectors` 声明生成计划，普通采集/关联/评估自动执行；一次提交只产生一个根执行，目标级失败保留为可重跑项。
- 自动采集器若 `side_effect` 为 `write`/`destructive`，或声明 `exclusive`/`confirm`，计划必须标记 `requires_confirmation`；未在提交中显式确认时禁止创建根执行。
- 模块在 `extension.access.credential_types` 声明凭据类型与字段结构；注册表只投影已启用模块及其祖先链，前端不得维护同义枚举。
- legacy capability 节点可由旧执行链运行，但新编排必须使用 function。
- `action_scope: onboarding` 的动作只投影到指挥台；`action_scope: project` 的动作只投影到满足 `subject_types` 的项目工作区。实际执行请求必须携带项目 `project_id`，执行记录归该项目；平台能力页只读定义，不直接运行。
