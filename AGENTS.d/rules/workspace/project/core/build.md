<!--
status: active
owner: lead
scope: workspace/project/core
enforced_by: review
updated: 2026-12-25
-->
# builder 与构建

- builder 实现在 `core/internal/build/`，由 `core/main.go` 的 `build` 子命令调用；不新增独立 main。
- builder 以 `module.json` 与启用清单为唯一输入，输出注册清单、前端片段、migration 顺序与单目录产物。
- `build` 子命令：`ops-platform build -tree <root> -out <start.json> -platform <version> [-enable id1,id2]`；`-enable` 为空表示全量；启动清单字段为 `schema_version/platform_version/generated_at/modules/registration_order/frontend/frontend_fragments/migrations/capabilities`；`frontend_fragments` 是 1.0 的 additive 字段，旧消费者可忽略。
- `serve -start <start.json>` 必须校验清单与树一致；B27 模块迁入后按清单裁剪注册，未启用模块不注册、不暴露 API、前端入口隐藏。
- builder 校验必填字段、type、ID 与目录、parent、entries、children、能力唯一、compatibility 与依赖；声明与实现不一致时构建失败。
- `entries.commands` 必须是目录；目录内每个 YAML 必须能按 `recipe/v1` 解析，且 `id` 属于本模块能力。
- `extension.recipe_capabilities` 列出的能力必须有对应配方文件；缺失、孤儿或重复都构建失败。
- `provides.object_types` 与 `relations` 参与全局校验：类型名唯一、关系两端已声明、三元组唯一、场景发现序号连续；每个对象类型必须声明 `category/category_title/category_order`。同一分类 ID 的标题与顺序必须全局一致，同一标题不得对应不同 ID；对象、功能、编排各自按自己的 `category_order` 排序，不要求不同 ID 复用同一顺序值。
- `relations[].discovery.capability` 必填且必须由某个模块提供；缺失或悬空都构建失败。
- builder 代码与 `manifest.md` 是唯一校验源；不维护第二份 JSON Schema 副本。
- 编排包必须在 context group 的 `children/` 下；context 不是 group 时构建失败。
- 骨架生成已并入 builder；`tooling/` 已删除，新增节点由 `module.json` 模板与 builder 校验。
- 目标为 Linux 时必须用 `make build-linux` / `make product-linux` 交叉编译；二进制必须 `CGO_ENABLED=0` 静态链接，目标机不要求 Go、Node 或 C 工具链。
- 配置优先级固定为命令行 > 环境变量 `OPS_*` > `conf/config.json` > 默认；凭据只允许 `env://`、`vault://`、`secret://`、`ref://`，明文拒绝。

## 前端片段

- builder 扫描启用模块的 `frontend/ui.yaml`，校验 schema、slot、extends、片段 ID、组件路径。
- `entries.frontend` 可选；存在时只能是 `frontend/ui.yaml` 或 legacy `frontend/index.md`；`ui.yaml` 存在时 `index.md` 必须删除；存量 6 个 legacy 由 072 清零。
- builder 按父→子解析 `ui.yaml` 叠加，输出 `start.json.frontend_fragments`；保留 `frontend` 模块 ID 列表兼容旧消费方。
- `frontend_fragments` 为数组，元素含 `module`、`extends`、`slots`、`components`，按模块 ID 排序。
- 未知 slot、非法 extends、越界组件、重复片段 ID、子删除父必填项或放宽安全约束，构建失败。
- `object.actions` 的 capability 必须已注册；子模块新增同 capability 的 action 不得把 `confirm` 或 `destructive` 从 true 降为 false。
- 未启用模块的片段不得进入 `frontend_fragments`。
- slot 注册表固定为 `object.card`、`object.list.columns`、`object.inspector.header`、`object.inspector.sections`、`object.actions`、`overview.widgets`、`execution.detail`、`project.home.widgets`、`view.toolbar`；新增 slot 先改规则。

## 功能与编排

- builder 校验 `provides.functions`：ID 唯一、handler 可解析、side_effect/mode 合法、输入输出字段类型与重名；必须声明 `category/category_title/category_order/subject_types/audience`，audience 仅 tool/reference/internal，subject_types 必须是已声明对象类型且不重复；不限定对象类型时必须显式写 `[]`，缺省构建失败。
- workflow 必须声明 `category/category_title/category_order/subject_types/action_scope`，subject_types 必须是已声明对象类型；不限定对象类型时必须显式写 `[]`，缺省构建失败；`action_scope` 仅允许 `onboarding`（指挥台接维/持续更新）或 `project`（项目内作业）；workflow 步骤必须声明 `function` 或 legacy `capability`；function 必须已声明；destructive 功能节点必须 `confirm: true`。功能自身是平台底层原子，不直接作为项目工作区动作入口。
- 对象类型可选声明 `match.signals`：出现时非空、规范化小写、同类型内不重复；它是观测证据匹配到该类型的唯一声明来源。没有 `match` 的类型不参与自动匹配。
- 步骤 `inputs` 只能引用 `${inputs.<name>}` 或 `${steps.<id>.outputs.<name>}`；引用必须存在，DAG 无环。
- `group` 只是展示分组，不参与状态机；`start.json` 输出 functions/orchestrations 清单。
