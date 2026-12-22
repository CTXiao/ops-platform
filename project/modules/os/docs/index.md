# 操作系统

- 对象类型 `os`，能力 `os.inventory`。
- 只读本机：hostname、/etc/os-release、内核、架构；不改系统、不装包、不改内核参数。
- 与服务器、服务的运行关系用 `association` 表达，`kind` 分别为 `runs_on`、`hosts_service`。
