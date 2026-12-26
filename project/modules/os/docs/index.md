# 操作系统

- 对象类型 `os`，能力 `os.inventory` 与 `os.resources`。
- `os.inventory`：只读本机 hostname、/etc/os-release、内核、架构；不改系统、不装包、不改内核参数。
- `os.resources`：纯内存归一调用方提供的只读观测快照，不执行命令、不读文件、不写库。
  - 输入 `observations`：白名单键 `os_release`、`uname`、`lscpu`、`meminfo`、`lsblk`、`lvm`、`df`、`ip`、`route`、`systemctl`、`rpm`、`dpkg`、`ss`、`lsmod`（支持少量别名）；值为文本或 `{status,text,exit_code,truncated}`。
  - 输出 `objects`、`relations`、`evidence`、`status`、`static`（平台/CPU/内存/存储/网络/内核模块）、`dynamic`（内核/包/服务/监听）、`sources`、`degradations`。
  - 状态：`ok|partial|unknown|forbidden|unsupported|malformed`；只输出结构、数量、状态与归一字段，不回传原始地址/MAC/主机名/序列号/命令行。
  - 命令白名单只作元数据声明，backend 不执行命令；原始快照截断由 `maxObservationBytes` 与 `truncated`/`exit_code` 显式降级。
- 与服务器、服务的运行关系用 `association` 表达，`kind` 分别为 `runs_on`、`hosts_service`。
