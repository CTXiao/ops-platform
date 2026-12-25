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
