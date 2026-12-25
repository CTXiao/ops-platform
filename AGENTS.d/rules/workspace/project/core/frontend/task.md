<!--
status: active
owner: lead
scope: workspace/project/core/frontend
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# 执行进度界面

- 前端必须按 Execution → Stage → Task → Action 四层展示总进度、阶段进度、任务进度、动作详情。
- 必须展示状态、耗时、重试次数、卡住标记、输出摘要、错误码与可读错误信息；禁止只给总百分比。
- 进度来自 SSE，断开时降级轮询；不得用本地估算替代服务端状态。
- 失败必须展示对应 stage/task/action 与可读原因，不只显示错误码。
- `waiting_confirmation`、`partial`、`retrying`、`cancelled` 必须有独立可见样式与文案。
- 指挥台接入配置由单一工作区承载：凭据多行编辑与删除、四类网段原始文本批量粘贴、后端规范化预览、显式绑定；类型与来源只读消费后端注册表，不提供自由文本来源或本地枚举。
- 指挥台接维入口提供计划预览与一次启动；不得要求用户逐条选择 onboarding 动作或手填 `observed`、`expected` 等内部参数；失败项可下钻并重跑。
- 指挥台单项目页以页内分页渐进披露凭据、网段、接入运行、发现与确认、覆盖与记录，禁止将全部大区块无分页纵向堆叠；后续新增接维区块必须归入已有分页或新增分页并保持首屏高度受控。
