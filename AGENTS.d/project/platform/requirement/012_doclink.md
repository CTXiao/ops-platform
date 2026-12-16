<!--
owner: lead
batch: B02
updated: 2026-12-16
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

## 关联

- 文档：`tooling/check`、`AGENTS.md` §4.2
- backlog：A001
