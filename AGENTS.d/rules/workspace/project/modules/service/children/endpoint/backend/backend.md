<!--
status: active
owner: lead
scope: workspace/project/modules/service/children/endpoint/backend
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# 后端只读实现约束

- 后端只解析受控只读观测并输出归一对象、关系、证据与能力状态，不持久化原始应答、业务数据或凭据。
- 命令/请求白名单固定；未知、不支持、权限不足、超时与畸形输入必须显式降级，不猜测、不重试到锁定、不执行写操作。
- 测试只用明确合成夹具，不含真实现网地址、主机名、序列号、口令、Token 或密钥。