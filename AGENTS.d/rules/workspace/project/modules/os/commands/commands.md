<!--
status: active
owner: lead
scope: workspace/project/modules/os/commands
enforced_by: review
updated: 2026-12-26
confirmed_by: human
-->
# commands

- 文件名取能力短名：`os.inventory` 对应 `inventory.yaml`。
- os-release 用 env 解析，键统一小写；hostname/kernel/arch 用 text 解析。
- 本目录只声明既有 `os.inventory` 配方的命令与解析，backend 不重复该配方的解析；新增原生 `os.resources` 的快照归一在 backend 内实施并以 `os.md`/backend 规则为准，不在此目录复制命令或解析。

