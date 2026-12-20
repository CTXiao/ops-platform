<!--
status: active
owner: lead
scope: workspace/git
enforced_by: review
updated: 2026-12-20
-->
# 跟踪范围

- 入库：`project/` 源码与构建配置、`AGENTS.md`、`.gitignore`、`.agents/skills/`、`AGENTS.d/`、已登记留存文件。
- 不入库：`outputs/` 中间产物、缓存、日志、大文件、密钥、真实凭据。
- 需要留存 `outputs/`：先登记路径，再由 lead 精确放行 `.gitignore`；禁止 `git add -f`。
- 子仓库、嵌套 `.git` 禁止。
- 生成物（`project/bin/`、`project/core/shell/dist/`、`__pycache__`）由 `.gitignore` 覆盖。
