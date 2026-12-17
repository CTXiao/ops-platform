<!--
status: active
owner: lead
updated: 2026-12-16
confirmed_by: human
-->
# 变更流程

## 触发

- 改 manifest 的 `id/path/parent/kind/features/dimensions`；
- 改目录/命名空间/文件位置；
- 改 API、DB schema、workflow、共享脚本、依赖/工具链。

## 输入

- 变更目标；
- 影响面清单；
- 兼容性判断；
- 迁移与回滚方案。

## 步骤

1. 判断变更类型：结构/契约/实现/依赖/文档。
2. 扫描引用：ID、路径、workflow capability、脚本、测试、文档。
3. 先改 manifest/契约，再改 payload。
4. 写迁移方案：旧数据、旧引用、旧脚本如何处理。
5. 写回滚方案：代码、schema、配置、数据如何回退。
6. 同次更新代码、测试、validator、check 脚本、`AGENTS.d` 文档。
7. 跑全量门禁，读 diff。

## 兼容矩阵

| 面 | 必须确认 |
|---|---|
| ID/path | 旧 ID 是否仍被引用；是否保留别名/迁移 |
| API | 请求/响应/错误码是否兼容 |
| DB | 是否需要 migration；旧数据是否可读 |
| workflow | capability 引用是否仍可解析 |
| 配置 | 旧键是否仍有效；默认值是否变化 |
| 脚本 | validator/check/Makefile 路径是否同步 |

## 闸门

- 不产生第二来源：同义表、目录、字段、生命周期、审计。
- 不留下悬空引用：旧 ID、旧路径、旧 capability、旧脚本。
- 破坏性变更必须有备份/回滚/确认。
- schema 变更必须有 migration 或明确“不兼容且拒绝启动”。
- validator/check 规则变更必须同次更新脚本和测试。
- 全量门禁通过才能提交。

## 输出

- diff；
- 门禁命令与结果；
- 迁移/回滚说明；
- 被删除/替代项的引用清理结果。

## 停止条件

- 引用未扫清；
- 破坏性变更无回滚；
- schema 变更无 migration；
- 门禁失败；
- 需要新增未登记命名空间/目录。

## 反模式

- 只改代码不改 manifest；
- 只改 manifest 不改 workflow/脚本；
- 用兼容层长期保留两套模型；
- 删除旧路径但未清理引用。

## 引用

- `AGENTS.md` §4；`AGENTS.d/agent/process/requirement.md`；`AGENTS.d/project/platform/spec/manifest.md`；`AGENTS.d/project/platform/spec/validation.md`。
