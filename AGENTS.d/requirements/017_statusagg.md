<!--
status: done
owner: dev
batch: B06
labels: tooling, status
priority: p1
targets: project
updated: 2026-12-18
depends: —
scope: project/platform/tooling/check/status.py, project/platform/tooling/check/commands.yaml, Makefile, .agents/skills/ops-status/SKILL.md
source: human 2026-12-18：ops-status 太慢（单次约 12 次工具调用、4 分钟），确认先做状态聚合脚本
design: —
decisions: —
-->

# 状态聚合脚本与 ops-status 绑定

## 问题（可复现）

- `/ops-status` 当前没有命令绑定：`.agents/skills/ops-status/SKILL.md` 只写“读需求清单、decision、design、manifest 状态”，解析与汇总全部落到执行会话手工完成。
- 2026-12-18 实测一次手工巡检：12 次工具调用、约 4 分钟。其中 3 次 PowerShell 递归扫描（输出被 `node_modules` 淹没）、2 次通读 289/483 行 Python、1 次手工正则审计 17 张卡。
- 同一批聚合数已可由现有命令秒级得到：`consistency.py` 203 ms 输出 `requirements=17 decisions=12 designs=1 open_tasks=18`；`validate.py` 716 ms 输出 `manifests=28 features=9 workflows=2`。两者已在 `check.ps1`、`make test` 内。
- 缺口只在“输出形状”：`consistency.py` 内部已算出 `open_by_rid`、`decision_rows`、`design_docs`，但只打印总数；`validate.py` 的 `Result` 已持有全部 manifest/feature/workflow 对象，也只打印计数。

## 目标

- 新增 `project/platform/tooling/check/status.py`，一条命令只读输出 5 段：需求状态计数、未完成执行项（需求号/owner/状态/验收）、pending 决策、active 设计、manifest 与 feature/workflow 计数及 kind 分布。
- 提供 `--json`：字段名与排序稳定（需求号、决策号升序），供后续命令与自动检查复用。
- 提供 `--next <NNN>` 与 `--preflight <NNN>`：返回该需求的下一个未完成执行项、以及 `/ops-build` 前置判定（角色、卡状态、未完成项）。
- `.agents/skills/ops-status/SKILL.md` 改为命令绑定：跑该命令，原样转述 5 段；仍不写文件。

## 非目标

- 不改卡格式：执行项 `阻塞=`/`解除=` 字段、卡头 `updated` 必填校验另开卡（见“未决”）。
- 不改 `consistency.py`/`validate.py` 的校验规则与退出码语义；不改需求、决策、设计正文。
- 不写任何文件、不进 `outputs/`；status 只读 stdout，与 skill“不落文件”一致。
- 不做语义评审：design 正文散文结论、决策备注文本不解析。

## 约束

- 复用 `consistency.py` 的 `parse_card`/`parse_decisions`/`parse_designs` 与 `validate.py` 的 `validate_tree`；正则与枚举只允许一份，禁止复制。
- 不新增运行时依赖；只用标准库。
- 输出顺序稳定；某段无数据时输出空段并注明，不省略段落。
- git 事实（分支、脏文件数）只读 `rev-parse` 与 `status --porcelain`。
- 计数必须与 `consistency.py`、`validate.py` 同源同值；任一不一致按缺陷处理，不得在 status.py 里另立口径。
- 拆出 `collect_status(root)` 纯函数：解析与渲染分离，供 020 的前置检查复用；`__main__` 只做参数与输出。

## 验收

1. `python project/platform/tooling/check/status.py` 退出 0，5 段齐全；各段计数与 `consistency.py`、`validate.py` 当次输出逐项相等（计数随卡变化，不写死为门槛）。2026-12-18 实测：done=11/accepted=8/doing=1/proposed=2、未完成执行项 25 条、pending 决策 2 条（D0008、D0013）、active 设计 2 份、manifests=28、features=9、workflows=2。
2. `--json` 输出可被 `python -c "import json,sys;json.load(sys.stdin)"` 解析；字段名与排序固定，二次运行逐字节一致（除 git 段）。
3. 断言脚本或人工核对：status.py 的 requirements/decisions/designs/open_items 计数与 `consistency.py` 输出逐项相等；manifests/features/workflows 与 `validate.py` 逐项相等。
4. `--preflight 009` 因 `proposed` 返回非 0 并给出原因；`--preflight 013` 返回 0 并列出未完成项；`--next 013` 只返回一条执行项。
5. `.agents/skills/ops-status/SKILL.md` 已绑定命令；会话执行 `/ops-status` 只需 1 次命令调用即可产出 5 段。
6. `project/platform/tooling/check/check.ps1` 全绿（含 `git diff --check`）。

## 未决

- 是否登记进 `commands.yaml` 与 `Makefile`（建议 `make status`）：属同一改动，本卡确认后执行。
- 未完成项是否按 owner 分组：建议默认按需求号排序并附 owner 列；需要分组再加 `--by owner`，不预置。
- 与 P1 格式增强（`阻塞=`/`解除=`、卡头 `updated`）是否同批：本卡不含；若合并，须先改 `requirement.md` 的执行项格式，再由本卡读取，顺序不能反。
- 决策↔执行项的结构化关联（如 D0008 具体挂 010 的哪一项）本卡不做，保持需求级 pending 校验。

## 必读

- `AGENTS.d/agent/process/requirement.md`、`AGENTS.d/agent/process/execution.md`（命令面与前置校验口径）。
- `project/platform/tooling/check/consistency.py`、`project/platform/tooling/validator/validate.py`（可复用 parser 与校验入口）。
- `.agents/skills/ops-status/SKILL.md`。

## 按需

- `project/platform/00_manifest.json`（tooling 节点与 kind 取值）。
- `AGENTS.d/requirements/013_v4compliance.md`（`--next`/`--preflight` 的活样本）。
- `AGENTS.d/project/platform/decision.md`（D0008 是唯一 pending，用于核对）。
- `AGENTS.d/project/platform/design/server_acceptance.md`（唯一 active 设计）。

## 不读

- `AGENTS.d/raw/`、历史聊天与探索记录（L3 证据，不进执行上下文）。

## 执行项

- [x] 读侧复用与 `collect_status` 纯函数 | owner=dev | 状态=done | 验收=import 可调用，计数与 consistency.py、validate.py 逐项相等
- [x] 文本与 `--json` 渲染 | owner=dev | 状态=done | 验收=5 段齐全、JSON 可解析、二次运行一致
- [x] `--next`/`--preflight` | owner=dev | 状态=done | 验收=009 非 0 且给出原因、013 为 0 并列出未完成项
- [x] 命令登记（`commands.yaml`、`Makefile`） | owner=dev | 状态=done | 验收=`make status` 可执行
- [x] `SKILL.md` 绑定 | owner=lead | 状态=done | 验收=会话 1 次调用产出 5 段
