<!--
status: active
owner: lead
scope: workspace/project/core/api
enforced_by: review
updated: 2026-12-25
confirmed_by: human
-->
# 能力契约

- 能力契约在 `core/api/capabilities/`；模块只能依赖该包，不得导入 `core/internal`。
- 能力 ID 全局唯一；契约 owner 为 group 或 service，adapter 只注册实现。
- 每个能力必须有明确 input/output、超时、可重试与进度；`Result` 必须带 `output`、`summary`、`artifacts`。
- `Request` 必须携带 `Attempt`/`MaxAttempts` 与 `Progress` 回调；能力在开始、关键阶段、结束必须上报进度。
- 能力必须经 `Request.Report` 上报进度，禁止直接调用 `Request.Progress`；`Report` 对 nil 回调安全。
- 能力不得直接写库；对象与关联写经 `core/api/storage`。
- 命令与运行配置中的凭据引用只允许 `env://`/`vault://`/`secret://`/`ref://`，不得进入命令行参数、日志或输出。
- 能力需要目标侧账密时只通过运行时提供的解密边界读取，且不得把明文写入进度、摘要、错误或结果；运行时发现凭据只可经 `Request.Secrets` 追加写入，不得读取既有明文。
- 运行时发现的凭据由能力调用方提交来源值，平台自动绑定执行所属项目、模块祖先链、能力/功能与版本；调用方不得自填项目或来源引用。
- 能力执行必须带 execution/stage/task/action 坐标并写审计。
