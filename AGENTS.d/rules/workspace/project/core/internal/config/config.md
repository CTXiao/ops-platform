<!--
status: active
owner: lead
scope: workspace/project/core/internal/config
enforced_by: review
updated: 2026-12-23
-->
# 配置与凭据

- 配置优先级固定：命令行 > 环境变量 `OPS_*` > `conf/config.json` > 默认。
- 只允许这四层，禁止模块自建第五种配置来源。
- 配置文件缺失可忽略，格式错误必须启动失败。
- 凭据只允许 `env://`、`vault://`、`secret://`、`ref://`；明文拒绝。
- `vault://` 未配置时必须报错，禁止静默降级为明文或空值。
- 配置中不得出现真实凭据；示例文件只写引用。
