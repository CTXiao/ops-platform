<!--
status: active
owner: lead
scope: workspace/project/modules/os/backend
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# backend

- 既有 `os.inventory` 由 `commands/inventory.yaml` 执行；backend 对该配方只做加载与注册，不复制其命令或解析。
- 配方成功后写 os 对象：身份为去空格并小写的主机名；主机名为空时不得写对象，summary 追加 not persisted；object_type os 的 ModuleID 固定为 os。以上持久化规则仅针对既有配方。
- backend 原生实现 `os.resources`：仅解析受控只读观测快照并输出静态/动态资源归一、显式降级与脱敏证据；不调用 sudo/写命令/文件或服务修改 API，不读取原始敏感标识，不持久化原始观察或业务数据。
- 两个能力注册失败都必须返回错误，不允许默默跳过。
