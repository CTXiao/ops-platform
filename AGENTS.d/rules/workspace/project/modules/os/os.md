<!--
status: active
owner: lead
scope: workspace/project/modules/os
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# 操作系统对象

- OS 是与服务器并列的独立对象类型 `os`，不放在 `modules/server/children/` 下。
- 只读采集：hostname、`/etc/os-release`、内核版本、架构；禁止安装软件包、改内核参数、改账号、重启。
- 能力 `os.inventory` 的 owner 固定为本模块；远程主机由编排包逐台调用，不在本模块内做多主机循环。
- 与服务器的关系用 `association` 表达，`kind` 固定 `runs_on`（OS → 服务器）。
- 与基础服务的关系由服务侧声明，`kind` 固定 `hosts_service`；本模块不反向写关联。
- 采集只读系统文件与命令输出；不得读取 `/etc/shadow`、私钥、凭据文件。
- `os.inventory` 保留现有版本/端口等对象采集语义；新增原生只读能力 `os.resources` 负责多架构资源归一，不能改变旧能力输出兼容性。
- 静态资源：发行版（bclinux 等）、架构 `x86_64|aarch64`、CPU 插槽/型号/核/线程、内存总量、块设备/分区/LVM PV/VG/LV/文件系统/挂载点摘要、NIC 类型（ethernet/bond/bridge/tun/veth/dummy 等）与归一地址摘要、内核模块。动态资源：内核/关键包版本、systemd 服务 active/failed、监听端口与进程数摘要。静态字段与运行时字段分离。
- 只读命令仅限 `/etc/os-release`、uname、lscpu、内存/块设备/网络/路由/服务/包/端口/内核模块的查询输出；禁止 sudo、安装/卸载包、写配置、启动/停止服务、kill、修改文件或进程内存。不得读取业务数据、私密文件、环境变量或原始地址标识。
- x86_64 Hygon 与 aarch64 Kunpeng 的差异字段显式归一；输出只含结构、数量、状态和合成/脱敏标识，原始 IP/MAC/序列号/主机名不回传、不落库。缺字段、权限不足、命令不支持、畸形输出分别显式 `partial|forbidden|unsupported|malformed|unknown`，不以默认值补齐。
