<!--
status: active
owner: lead
updated: 2026-12-17
source: AGENTS.d/project/archive/v4_landing_plan.md
-->
# AI 边界

- 平台是唯一执行入口；外部大模型只拿只读、脱敏、裁剪后的上下文。
- 允许字段白名单：task/node/step 状态、摘要、错误分类、能力 ID、对象标准字段；禁止凭据、原始日志全文、完整配置。
- 外部模型返回的建议必须回到平台，经人工确认后才能触发操作。
- 任何 AI 相关读取/建议调用写审计：谁、何时、取了哪些字段、返回了什么摘要。
- 只读接口在 `core/ai`；实现可替换，不改变 Task/Workflow 主干。
- 凭据、密钥、令牌永不出现在 AI 上下文；只传引用与掩码值。
