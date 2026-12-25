<!--
status: active
owner: lead
scope: workspace/project
enforced_by: review
updated: 2026-12-25
-->
# module.json 规范

## 位置与角色

- 每个节点根必须有 `module.json`，文件名固定；`00_manifest.json` 已清零，出现即失败。
- `core/` 不是模块，不写 `module.json`。
- `module.json` 是构建与启动唯一输入；builder 只读它，不靠目录名猜。
- 只做声明与引用；禁止实现代码、长文档、密钥、实例信息、workflow 正文。
- `project/platform.json` 声明平台版本与运行环境；`depends_on.platform` 不得高于它。

## 必填字段

| 字段 | 类型 | 说明 |
|---|---|---|
| `schema_version` | string | 固定 `1.0` |
| `id` | string | 模块完整点分 ID，与目录路径去掉 `children/` 后一致 |
| `type` | string | `group/adapter/service/orchestration` |
| `version` | string | semver |
| `display_name` | string | 展示名 |
| `parent` | string/null | 父模块 ID；顶层为 null |
| `depends_on` | object | `modules`、`contracts`、`platform` 三项必填 |
| `provides` | object | `capabilities`：契约或实现 ID；`object_types` 与 `functions` 可选声明 |
| `compatibility` | object | `object_types`、`vendors`、`models`、`os_versions` |
| `entries` | object | `backend`、`frontend`、`api`、`db`、`docs`、`workflow` 中实际存在项，至少一项 |
| `children` | array | 直接子模块完整 ID |
| `packaged` | bool | 可选；只由打包步骤写入产物树，源码树出现即非法 |
| `extension` | object | 可选；平台不解释的扩展，缺省视为空对象 |

- `depends_on.contracts` 与 `compatibility` 的版本范围必须可解析。
- 契约 ID 全局唯一；契约 owner 必须是 group 或 service，同一能力最多一个非 adapter owner；adapter 的 `provides` 允许与契约同名作为实现，实现单独登记；同一模块内能力 ID 不得重复。
- `orchestration` 的 `provides.capabilities` 必须为空；编排只引用能力，不声明能力。
- `entries` 只列实际存在的层，至少一项，路径相对模块根且必须存在。
- `packaged: true` 只允许出现在产物树；源码树扫描遇到即失败；产物树用 `ScanPackaged` / `build -packaged` 校验，此时 `backend`、`api` 可缺席。
- `children` 只列直接子模块；builder 校验目录与 `children` 双向一致。
- 声明能力的模块必须在模块根提供 `fixtures.json`，覆盖全部 `provides.capabilities`；缺项构建失败。
- `provides.object_types` 每项声明 `name/display_name/identity` 与分类三元组 `category/category_title/category_order`；分类 ID 与标题全局唯一一致，顺序只在本声明域内排序。
- `provides.functions` 可选，声明独立功能：`id/title/handler/category/category_title/category_order/subject_types/audience/side_effect/mode/inputs/outputs`；功能 ID 全局唯一。
- 功能 `subject_types` 键必须出现，不限定对象类型时显式写 `[]`；引用必须是已声明对象类型；`audience` 仅 `tool/reference/internal`；功能分类与对象/编排分类共享同一 ID/标题唯一口径。
- `handler.type` 仅 `capability`（复用已注册能力）或 `core`（已注册平台处理器）；`side_effect` 仅 `read/write/destructive`；`mode` 仅 `sync/async`。
- 输入输出字段为 `name/type/required/description/enum`；类型限定为 string/number/integer/boolean/enum/object/array/any 与 project_id/credential_id/target_id/object_id/relation_id/evidence_id/baseline_id/execution_id/secret_ref 及约定数组类型。
- 功能不携带 S1/S2/S3 阶段；阶段只是编排 group 展示字段。
- 父子继承面、不可继承面与三个算法见 `modules/inheritance.md`。

## 生命周期

- `version` 用 semver；字段只增不删，删字段或改语义升主版本。
- `type` 由 `module.json` 声明，不靠目录名。

## 校验

- builder 按本规则与 `core/build.md` 校验必填、type、版本、依赖、能力唯一、children、entries；不维护第二份 JSON Schema。
- 声明与实现不一致时构建失败，错误必须列出缺失项。
- 旧 `00_manifest.json` 不再兼容：扫描到时按未知节点直接失败。
