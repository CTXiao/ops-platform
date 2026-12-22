<!--
status: active
owner: lead
scope: workspace/rule
enforced_by: review
updated: 2026-12-20
-->
# 规则树与 scope

- `rules/` 下每个目录都是 scope；目录内直接放置的每个 `.md` 是该 scope 的规则；子目录是子 scope，不递归读取。
- `rules/workspace/` 是公共根，不扁平化；`rules/` 本身不放规则文件。
- 规则默认作用于当前 scope 及全部后代；子 scope 只能加严，不能放宽父规则。
- 父 scope 已有内容，子 scope 不复述、不加指针；子 scope 只写增量条件或对象收窄。
- 规则文件只写本 scope 及后代都成立的规则；只属于子 scope 的规则必须放子 scope。
- 父 scope 禁止描述子 scope 细节；需要时只写一行指针。
- 非绑定的背景、方案、备选、历史、理由必须放 `requirements/`；规则放 `rules/`。
- scope 目录名必须是 subject 名词；禁止 `contract/`、`method/`、`design/`、`misc/`、`other/`、`shared/` 等分类目录。
- 其他 scope 只在实际使用时创建，不建空目录；归档目录 `_archive/` 按需创建。
- 新增 scope 必须由 lead 批准，并在 `AGENTS.md` 的读取判定中可达。
