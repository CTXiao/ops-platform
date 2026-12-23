<!--
status: active
owner: lead
scope: workspace/project/core
enforced_by: review
updated: 2026-12-22
-->
# builder 与构建

- builder 实现在 `core/internal/build/`，由 `core/main.go` 的 `build` 子命令调用；不新增独立 main。
- builder 以 `module.json` 与启用清单为唯一输入，输出注册清单、前端片段、migration 顺序与单目录产物。
- `build` 子命令：`ops-platform build -tree <root> -out <start.json> -platform <version> [-enable id1,id2]`；`-enable` 为空表示全量；启动清单字段固定为 `schema_version/platform_version/generated_at/modules/registration_order/frontend/migrations/capabilities`。
- `serve -start <start.json>` 必须校验清单与树一致；B27 模块迁入后按清单裁剪注册，未启用模块不注册、不暴露 API、前端入口隐藏。
- builder 校验必填字段、type、ID 与目录、parent、entries、children、能力唯一、compatibility 与依赖；声明与实现不一致时构建失败。
- `entries.commands` 必须是目录；目录内每个 YAML 必须能按 `recipe/v1` 解析，且 `id` 属于本模块能力。
- `extension.recipe_capabilities` 列出的能力必须有对应配方文件；缺失、孤儿或重复都构建失败。
- `provides.object_types` 与 `relations` 参与全局校验：类型名唯一、关系两端已声明、三元组唯一、场景发现序号连续。
- `relations[].discovery.capability` 必填且必须由某个模块提供；缺失或悬空都构建失败。
- builder 代码与 `manifest.md` 是唯一校验源；不维护第二份 JSON Schema 副本。
- 编排包必须在 context group 的 `children/` 下；context 不是 group 时构建失败。
- 骨架生成已并入 builder；`tooling/` 已删除，新增节点由 `module.json` 模板与 builder 校验。
- 目标为 Linux 时必须用 `make build-linux` / `make product-linux` 交叉编译；二进制必须 `CGO_ENABLED=0` 静态链接，目标机不要求 Go、Node 或 C 工具链。
- 配置优先级固定为命令行 > 环境变量 `OPS_*` > `conf/config.json` > 默认；凭据只允许 `env://`、`vault://`、`secret://`、`ref://`，明文拒绝。
