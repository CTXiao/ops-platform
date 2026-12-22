<!--
status: active
owner: lead
scope: workspace/project/core/api
enforced_by: review
updated: 2026-12-20
-->
# 认证与鉴权

- 默认反向代理鉴权；不引入内建账号体系与凭据存储。
- 代理注入的已认证身份是唯一 trust boundary；应用不自行解析登录凭据。
- 所有写操作与执行入口必须校验身份；未认证请求拒绝。
- 权限不足返回明确错误码；不静默降级为匿名。
- 审计记录：谁、何时、对什么对象、执行什么动作、结果。
- 认证中间件在本目录；其他模块不得自建登录/会话。
- 需要内建 RBAC 时先改本规则与需求卡，不直接加表。
