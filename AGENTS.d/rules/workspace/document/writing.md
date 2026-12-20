<!--
status: active
owner: lead
scope: workspace/document
enforced_by: review
updated: 2026-12-20
-->
# 写作规则

- 一行一条规则；只写可执行约束，不写背景、形容词、口号。
- 规则自包含；不写“先读 `AGENTS.md`”，只写 `AGENTS.md` 优先。
- 全局规则只写一次；角色细节只写 `../agent/roles/`；其余用路径引用。
- 优先用目录位置表达适用面；`applies_to`/访问字段只作最后手段，且必须定义过期与校验。
- 表格只做映射；列表只做规则；代码块只放命令与模板。
- 每条门禁必须有命令或检查项；无检查项的规则删除。
- 文档首屏给结论或当前状态；细节后置。
- manifest/JSON/YAML 的结构字段多值用数组；卡头 `targets`/`labels`/`depends`/`scope`、决策表 `target` 沿用逗号分隔；禁止在结构数据里用逗号串。
- 稳定高频检查必须脚本化：默认跑 `project/tooling/check/check.ps1`（Linux 用 `check.sh`），LLM 只解释失败。
- 证据 = 命令 + 结果摘要 + diff；禁止“应该可以”。

## 预算

| 文件 | 上限 |
|---|---|
| `AGENTS.md` | 50 行 |
| 单个 skill | 30 行 |
| 单个规则文件 | 150 行 |

- 任何入口不复制其他入口正文；摘要只做导航。
- `execution.md` 的命令表是 ops 命令唯一权威源；`project/tooling/check/commands.yaml` 只列项目工具命令；两者不互相复制。

## 规则关系

- `requirements/` 是非绑定输入；`rules/` 是 binding 规则。
- 不写 mode、kind、source；规则不要求读 skill。
- 不建 `shared/`、`common/`；共享规则上移到最近共同祖先。
- 规则冲突停下裁决，不自行取舍。
