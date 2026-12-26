<!--
status: active
owner: lead
scope: workspace/project/modules/virt
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# KVM/libvirt 虚拟化只读对象模型

- 顶层 `virt` 拥有 Hypervisor Host 与其 Guest Domain 对象及关系；对象类型为 `virt_host`、`virt_domain`，不复制 OpenStack/K8s 对象模型。
- 静态字段：节点/虚拟化类型（kvm/qemu）、libvirt/工具版本、Domain 配置摘要（vCPU、内存、磁盘数量/容量摘要、接口数量与类型）。动态字段：Domain 状态 `running|paused|shutoff|crashed|unknown` 与资源使用摘要；静态配置与动态状态分开。
- 只允许只读查询接口/命令（list、dominfo、domstats、version 等的只读动词），禁止 start/shutdown/destroy/reboot/suspend/resume/migrate/save/restore/snapshot/attach/detach/define/undefine/autostart 或修改 socket 权限、存储池、网络配置。
- 默认使用最小权限只读访问，不以 root 或更高权限绕过；权限不足、不可达、超时、字段缺失、解析不支持分别显式 `forbidden|unavailable|timeout|degraded|unsupported|unknown`，失败不猜测 Domain 状态。
- 模块凭据类型 `virt_readonly` 的 `project_id` 与 `host_id` 是权威绑定身份；handler 必须要求 `credential_id` 并仅从 `request.Credentials.Resolve` 取材料，入参 `project_id`/`host_id` 必填且与材料完全一致，不一致零 runner 调用并拒绝。
- 默认 `Register` 不注入本机 `virsh` 执行器：无服务端显式绑定的只读 `CommandRunner` 时返回 `target_binding_required`/非 nil error，不访问平台宿主 libvirt；测试与受控集成仅通过显式注入信任构造。参数/绑定失败、权限不足、不可达、不支持、超时、取消、全部查询失败必须返回非 nil 分类 error（超时/取消保留 `context` 哨兵）并保留脱敏 payload；字段缺失等软降级方可成功。
- 输出只含归一 ID、合成测试标识与摘要；不保存或输出原始 Domain XML、真实 UUID/MAC/IP、磁盘/存储路径、主机名、密钥。证据只含能力、来源、时间、安全摘要。