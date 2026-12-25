<!--
status: active
owner: lead
scope: workspace/project/core/internal/build
enforced_by: review
updated: 2026-12-25
-->
# build

- 声明分类由 builder 统一校验：`object_types`、`functions`、`workflow.yaml` 的 `category` 必须是 `[a-z][a-z0-9_]*`，`category_title` 非空，`category_order >= 1`。
- 同一 `category` 只能对应同一标题与顺序，同一标题只能对应同一 ID；跨声明冲突构建失败。
- 分类校验归 `taxonomy.go`，属于 `Scan`/`ScanPackaged` 的必过校验，不依赖前端或运行期。
- 对象类型/功能/编排共用同一分类声明集合：ID 相同必须标题与顺序相同；标题不可被不同 ID 复用。
- 功能 `audience` 只允许 `tool/reference/internal`；功能与 workflow 的 `subject_types` 键必须出现，不限定对象类型时显式写 `[]`；引用必须是已声明对象类型，重复、悬空或缺省构建失败。
- 对象类型可选 `match.signals`；出现时必须是规范小写标识符数组、至少一项且同类型不重复。匹配只在声明了 `match` 的类型之间进行，信号缺失不得猜测类型。
- workflow `action_scope` 必填，仅允许 `onboarding/project`；构建失败不得启动服务。
