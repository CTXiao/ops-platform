<!--
status: done
owner: lead
batch: B02
labels: docs, tooling
priority: p1
targets: workspace
updated: 2026-12-18
source: human 2026-12-16：文档迁移后需要自动发现悬空引用
-->

# 文档链接与旧路径检查

## 目标

把文档路径与链接检查纳入门禁，替代人工搜索。

## 范围

- 包含：`tooling/check` 增加旧路径与失效引用检查。
- 不含：语义正确性审阅。

## 验收

- 故意写入旧路径能被拦下；`make check` 通过。

## 执行项

- [x] 文档链接与旧路径自动检查 | owner=dev | 状态=done | 验收=旧路径引用被拦下，make check 通过
  - 范围：AGENTS.d 与 AGENTS.md 内的相对链接、旧 `docs/` 路径、指向不存在文件的引用。
  - 复用：`tooling/check/consistency.py` 的扫描入口；不新建第二个检查脚本。
  - 反例：删除被引用的文件后 check 失败；全部合法时通过。
  - 交回：dev 实现并报告，lead 勾选与改卡状态（卡 owner=lead，dev 只在自己名下卡勾选）。

## 关联

- 文档：`tooling/check`、`AGENTS.d/project/platform/spec/validation.md`
