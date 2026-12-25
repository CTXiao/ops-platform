<!--
status: active
owner: lead
scope: workspace/project/modules/server/children/bmc/commands
enforced_by: review
updated: 2026-12-23
-->
# commands

- 文件名取能力短名：`server.bmc.inventory` 对应 `inventory.yaml`；文件内 `id` 必须等于能力 ID。
- 命令、解析、去噪写在同一文件，采集内过滤不拆到 rules。
- 敏感参数只走 `OPS_INPUT_*` 环境变量，禁止把凭据写进命令或 `extension`。
- 可选参数用 shell 默认展开表达，不引入模板条件语法。
- 身份模板按优先级排列，命中第一个非空值即用；全空时不写对象。
