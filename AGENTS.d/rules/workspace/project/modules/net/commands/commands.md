<!--
status: active
owner: lead
scope: workspace/project/modules/net/commands
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# 网络只读命令目录

- 命令目录只声明静态查询模板与能力族映射，不包含写模式、配置提交、保存、重启、清空、复位、账号或 ACL 修改。
- 模板由后端只读白名单校验；应答解析失败显式降级，不将命令定义或合成的原始输出写入证据。
- 厂商差异仅限展示/查询动词与只读子句，不改变凭据边界、超时与不跨目标重试约束。