<!--
status: active
owner: lead
scope: workspace/project/modules/service/children/endpoint
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# 服务入口只读指纹

- `service.endpoint` 拥有服务入口的只读观测对象，继承 `service` 域；模式固定为 `http|ftp|nacos`，对象类型使用 `service_endpoint`。
- 静态字段：入口标识（合成或归一 target）、协议、归一端口、观测时点。动态字段：可达性、健康分类、指纹与能力结果；不创建新的基础服务对象。
- 健康分类固定为 `reachable|auth_required|degraded|service_defect|incompatible|timeout|unreachable|unsupported|unknown`；每项带原因码，不保存原始错误正文。
- HTTP(S) 只允许 GET/HEAD，不携带业务凭据/Cookie，不提交登录、不跟随到其他主机、不扫目录、不枚举。响应体大小、头数量、重定向次数、超时与并发受限；只取状态码、白名单响应头摘要、TLS 结果与登录/SSO/MFA/前端框架等页面信号。产品/版本只记录已观测证据，不从登录页或开发端口猜。
- TLS 默认按系统信任校验；仅允许在单个目标输入上显式配置 CA 或证书固定，不做全局关闭校验。
- FTP 只允许 TCP 建连读取欢迎横幅与只读能力查询，不发送 USER/PASS、目录列表、下载或上传。`tcp_wrappers` 等拒绝横幅归为 `service_defect`，不重试登录。
- Nacos 只允许公开的 GET `/nacos/v1/console/server/state` 元数据，提取版本、启动模式、认证开关等公开字段；不登录、不读用户/配置/业务数据。
- 输出含 endpoint 对象、必要关联、证据与能力状态；不保存响应体、Cookie 值、Token、认证头或完整 URL 查询串。