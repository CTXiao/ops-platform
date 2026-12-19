<!--
status: done
owner: dev
batch: B06
labels: tooling, command
priority: p2
targets: project, agent
updated: 2026-12-18
depends: 017,019
scope: project/platform/tooling/check/preflight.py, project/platform/tooling/check/commands.yaml, .agents/skills/ops-publish/SKILL.md, .agents/skills/ops-archive/SKILL.md, .agents/skills/ops-review/SKILL.md, AGENTS.d/agent/process/execution.md
source: human 2026-12-18：P2 整理；review/publish/archive 前置判定靠人工（017 分析）
design: —
decisions: —
-->
# ops 命令前置检查

## 问题

- `/ops-publish` 的前置条件（工作树干净、门禁绿、设计全 active、版本号合法、tag 不存在）全靠 release 会话手工确认，缺一步就是一次失败发布。
- `/ops-archive` 要“确认没有被引用为 active 规则”，目前靠人肉 grep；漏一处就产生断链。
- `/ops-review` 判断“改动是否越界”只能通读 diff；缺一份“文件 → 归属 owner”的机读清单。

## 目标

- 新增 `tooling/check/preflight.py`，三个子命令，全部默认只读、用退出码表达通过/阻断/用法错误（0/1/2）。
- `publish --version X`：工作树干净、quick 门禁绿并打印摘要、无 active 之外被引用的设计、版本号 `\d+\.\d+\.\d+`、`v<version>` tag 不存在；任一不满足列出原因。
- `archive <path> --dry-run`：目标必须存在且在 `AGENTS.d/` 下；列出引用命中的文件与行；打印将改写的 frontmatter 与移动目标；不写文件。
- `review`：输出改动文件清单与归属——`project/` 路径取最近 manifest 及其 `owner`，`AGENTS.d/` 路径标注目录归属；供评审判定越界。

## 范围

- 包含：`tooling/check/preflight.py`、`commands.yaml`（登记）、相关 `SKILL.md` 与 `execution.md` 命令面的引用。
- 不含：执行发布/打 tag、执行归档移动、语义级越界判定、解析 `roles.md` 角色表。

## 约束

- 在 017 合入后启动，复用 `status.collect_status` 与 `validate.validate_tree`，不重复实现解析。
- 只读：除 `git rev-parse`/`status`/`tag --list` 外不产生副作用；archive 的 dry-run 前后 `git status` 必须一致。
- 输出稳定排序；阻断原因可独立阅读，不依赖上下文。
- 不改 SKILL 的职责边界：写动作仍由对应角色执行。

## 验收

1. 工作树有未提交改动时 `preflight.py publish --version 0.1.0` 非 0，并列出脏文件；干净且 quick 绿时为 0。
2. tag 存在性判定正确：对已存在 tag 返回非 0、不存在返回 0；验证用临时克隆或 `--dry-run`，不在本仓创建/删除 tag。
3. `preflight.py archive AGENTS.d/archive/<file>.md --dry-run` 列出引用文件行与改写预览，退出后 `git status` 无变化；目标不在 `AGENTS.d/` 或不存在时返回 2。
4. `preflight.py review` 对当前改动逐文件给归属：`AGENTS.d/.../../../requirements/017_statusagg.md` 归 requirement/lead 域，`index.md` 同域，`project/` 文件带 manifest owner。
5. `commands.yaml` 已登记；`execution.md` 命令面注明 publish/archive/review 的前置命令。

## 未决

- publish 是现场跑 `-Quick` 还是要求调用方先跑：建议现场跑并打印摘要，避免“我跑过了”的口头证据。
- review 是否解析 `roles.md` 得到角色写域：建议不解析（散文表），只给 manifest owner 与目录。
- 归档改写是否允许 `--apply` 一步完成：建议先只 dry-run，写动作仍走 `/ops-archive` 的会话流程。

## 必读

- `project/platform/tooling/check/status.py`（017 产物）、`AGENTS.d/agent/process/git.md`（提交与 tag 红线）。
- `.agents/skills/ops-publish/SKILL.md`、`.agents/skills/ops-archive/SKILL.md`、`.agents/skills/ops-review/SKILL.md`。

## 按需

- `AGENTS.d/agent/process/workspace.md`（归档目录边界）。
- `project/platform/tooling/check/commands.yaml`（登记格式）。

## 不读

- `AGENTS.d/raw/`、历史聊天。

## 执行项

- [x] `preflight.py publish` | owner=dev | 状态=done | 验收=脏树/已存在 tag 非 0，干净+quick 绿为 0
- [x] `preflight.py archive --dry-run` | owner=dev | 状态=done | 验收=列引用与改写预览且零写入
- [x] `preflight.py review` 改动归属 | owner=dev | 状态=done | 验收=每文件有归属，project 路径带 manifest owner
- [x] 命令登记与文档引用 | owner=lead | 状态=done | 验收=commands.yaml 登记、execution.md 与三个 SKILL 引用前置命令
