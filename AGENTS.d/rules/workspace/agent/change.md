<!--
status: active
owner: lead
scope: workspace/agent
enforced_by: review
updated: 2026-12-20
-->
# 变更流程

## 触发

- 以下变更必须走本流程：改 manifest 的 `id/path/parent/kind/features/dimensions`。
- 改目录、命名空间或文件位置。
- 改 API、DB schema、workflow、共享脚本、依赖或工具链。
- 改 binding 规则或 `AGENTS.md` 读取判定。

## 步骤

1. 必须判断变更类型：结构/契约/实现/依赖/文档/规则。
2. 必须扫描引用：ID、路径、workflow capability、脚本、测试、文档、规则。
3. 必须先改 manifest/契约/规则，再改 payload。
4. 必须写迁移方案：旧数据、旧引用、旧脚本如何处理。
5. 必须写回滚方案：代码、schema、配置、数据、规则如何回退。
6. 必须同次更新代码、测试、validator、check 脚本、规则与文档。
7. 必须读 diff 并留检查记录。

## 兼容矩阵

| 面 | 必须确认 |
|---|---|
| ID/path | 旧 ID 是否仍被引用；是否保留别名/迁移 |
| API | 请求/响应/错误码是否兼容 |
| DB | 是否需要 migration；旧数据是否可读 |
| workflow | capability 引用是否仍可解析 |
| 配置 | 旧键是否仍有效；默认值是否变化 |
| 脚本 | validator/check/Makefile 路径是否同步 |
| 规则 | 旧路径引用是否已全局替换；是否留下双份规则 |

## 闸门

- 禁止产生第二来源：同义表、目录、字段、生命周期、审计、规则。
- 禁止留下悬空引用：旧 ID、旧路径、旧 capability、旧脚本、旧 skill。
- 破坏性变更必须有备份、回滚与确认。
- schema 变更必须有 migration，或明确“不兼容且拒绝启动”。
- validator/check 规则变更必须同次更新脚本和测试。
- 引用清理与检查记录必须齐全才能提交。

## 必须输出

- 必须产出：diff、检查记录、迁移/回滚说明、被删除/替代项的引用清理结果。

## 停止条件

- 引用未扫清、破坏性变更无回滚、schema 变更无 migration、验证不通过、需要新增未登记命名空间/目录。

## 禁止

- 禁止只改代码不改 manifest；只改 manifest 不改 workflow/脚本。
- 禁止用兼容层长期保留两套模型。
- 禁止删除旧路径但不清理引用。
