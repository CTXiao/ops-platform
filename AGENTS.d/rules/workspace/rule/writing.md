<!--
status: active
owner: lead
scope: workspace/rule
enforced_by: review
updated: 2026-12-20
-->
# 规则写作

- 一行一条规则；只写判定条件（必须/禁止/只允许/默认）。
- 背景、定义、示例、反例、动机、后果、输出物不属于规则；需要保留必须放 `requirements/`，否则删除。
- 每条规则必须有命令或 review 检查项；无检查项必须删除。
- 全局规则只写一次；其余必须用路径引用，禁止复制正文。
- 优先用目录位置表达适用面；`applies_to`/访问字段只作最后手段，且必须定义过期与校验。
- 表格只做映射；列表只做规则；代码块只放命令。
- manifest/JSON/YAML 的结构字段多值必须用数组；卡头 `targets`/`labels`/`depends`/`scope`、决策表 `target` 沿用逗号分隔；禁止在结构数据里用逗号串。
- 稳定高频检查必须脚本化：默认跑 `project/tooling/check/check.ps1`（Linux 用 `check.sh`），LLM 只解释失败。
- 证据必须是命令 + 结果摘要 + diff；禁止“应该可以”。
- 规则文件禁止写 `mode`、`kind`、`source`；规则禁止要求读 skill。
- 规则冲突必须停下裁决，禁止自行取舍。

## 预算

| 文件 | 上限 |
|---|---|
| `AGENTS.md` | 50 行 |
| 单个 skill | 30 行 |
| 单个规则文件 | 150 行 |

- 任何入口禁止复制其他入口正文；摘要只做导航。
- `../agent/execution.md` 的命令表是 ops 命令唯一权威源；`project/tooling/check/commands.yaml` 只列项目工具命令；两者禁止互相复制。
