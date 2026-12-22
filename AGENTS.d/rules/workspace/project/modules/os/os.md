<!--
status: active
owner: lead
scope: workspace/project/modules/os
enforced_by: review
updated: 2026-12-22
-->
# 操作系统对象

- OS 是与服务器并列的独立对象类型 `os`，不放在 `modules/server/children/` 下。
- 只读采集：hostname、`/etc/os-release`、内核版本、架构；禁止安装软件包、改内核参数、改账号、重启。
- 能力 `os.inventory` 的 owner 固定为本模块；远程主机由编排包逐台调用，不在本模块内做多主机循环。
- 与服务器的关系用 `association` 表达，`kind` 固定 `runs_on`（OS → 服务器）。
- 与基础服务的关系由服务侧声明，`kind` 固定 `hosts_service`；本模块不反向写关联。
- 采集只读系统文件与命令输出；不得读取 `/etc/shadow`、私钥、凭据文件。
