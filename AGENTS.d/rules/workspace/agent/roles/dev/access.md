<!--
status: active
owner: lead
scope: workspace/agent/roles/dev
enforced_by: review
updated: 2026-12-21
-->
# dev 权限

- 可写：`project/`、`AGENTS.d/requirements/NNN_*.md` 的执行项（B06+ 为 `## 标准需求卡` 的 `execution_items`，legacy 为 `## 执行项`）、`outputs/output_project/`、`outputs/output_agent/dev/`。
- 可读：卡与卡声明的 binding 规则、manifest、测试结果、日志。
- 不可写：`AGENTS.md`、`AGENTS.d/rules/`、其他帽目录、未登记路径。
- 不可改需求范围、不可改 binding 规则；需要改规则：停，交 lead。
- 不写密钥、真实凭据、生产数据；不提交构建产物、缓存、日志、大文件。
- 只勾自己名下需求的执行项；需求状态与新增需求仅 lead 写。
