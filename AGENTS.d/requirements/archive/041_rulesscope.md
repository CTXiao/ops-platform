<!--
status: done
owner: lead
batch: B26
labels: governance, rules, structure
priority: p1
hats: lead, dev
actions: design, migrate, implement, verify
targets: agent, workspace, project
updated: 2026-12-20
depends: —
scope: AGENTS.md, AGENTS.d/rules/**, AGENTS.d/requirements/**, AGENTS.d/agent/**, AGENTS.d/workspace/**, AGENTS.d/project/**, AGENTS.d/decisions/**, .agents/skills/**, project/tooling/check/**, project/tooling/scaffold/**
source: human 2026-12-19 提出并逐步确认：AGENTS.d 只保留 requirements 与 rules 两个维度；rules 下以 workspace 为根，目录即 scope，目录内 .md 即该 scope 的规则；2026-12-20 确认按本卡落地
design: —
decisions: —
-->

# rules 目录与作用域模型

## 问题

- 当前 AGENTS.d 同时存在 requirements、decisions、agent/rules、agent/methods、workspace/rules、workspace/methods、project/spec、project/design 等多个分类。
- 规则、方法、设计、契约、历史混在不同目录，AI 需要先判断“这是规则还是背景”，才能决定是否遵守。
- 讨论已确定简化方向：AGENTS.d 只保留 requirements 与 rules 两个维度；rules 内目录即 scope，目录内 .md 即该 scope 的规则。

## 背景与原始要求

- 原始方向：`AGENTS.d` 只保留 `requirements` 与 `rules` 两个维度；`rules` 下以 `workspace` 为根。
- 原始约束：目录即 scope，目录内 `.md` 即该 scope 的规则；`.md` 是规则，目录不是 kind 分类。
- 原始取舍：`git` 必须是目录；`project` 单数对齐；`workspace` 不冗余；`done` 卡不迁移格式，直接归档；未完成卡由 human 统一安排。
- 原始要求：需求卡不能为了格式化丢失原有信息；背景、原始要求、硬约束、已否方案、未决必须能在卡内找到。
- 完整对话是 L3 证据；卡内保留含义性原话与硬约束，不复制全文。

## 结论

- 两维度：`requirements/` 是非绑定输入；`rules/` 是绑定规则。
- `rules/` 下每个目录都是 scope；目录内直接放置的每个 `.md` 都是该 scope 的规则；子目录是子 scope，不递归读取。
- `rules/` 内所有规则都是 binding；不再区分 constraint、contract、method、design、mode、kind。
- 非绑定的背景、方案、备选、历史、理由放 `requirements/`。
- 公共规则放 `rules/workspace/`；`agent`、`project`、`git` 是 `workspace` 的子 scope，彼此平级。
- 子 scope 继承父 scope 规则；子 scope 只能加严/具体化，不能放宽父规则。
- 一个任务按“角色 + 目标 + 动作”组合加载 scope，不只加载单个路径。
- `rules/workspace` 是显式公共根，不扁平化；`project` 用单数，对齐开发目录 `project/`。

## 规则影响

- 本卡只记录模型，不改现有规则。
- 落地时影响 `AGENTS.d/rules/workspace/**` 与 `AGENTS.md`；具体映射见「迁移映射」。
- 不修改 `project/` 代码。

## 读取判定

- 目标：`AGENTS.d/rules/workspace` 与 `AGENTS.md`。
- hats：lead（本卡）；执行时只加载当前 hat。
- 动作：设计/规则迁移；提交前读 `rules/workspace/git/`。

## 通用规则

以下规则是落地规则本身，不是当前目录清单；新增目录/规则按这些规则判定。

- `rules/` 下任何目录都是 scope；目录内直接放置的每个 `.md` 都是该 scope 的规则；文件不是 scope。
- 规则默认作用于当前 scope 及全部后代；子 scope 只追加/加严，不能放宽父规则。
- 公共规则放最近共同祖先；独立规则放子 scope；同一规则只写一处。
- 规则集不同的兄弟不要放在同一父下；插入共同父 scope 分组，把子集规则放在分组，全量规则留父级。
- 目录只在有直接规则或子 scope 时创建；不建空目录；`_archive/` 按需创建。
- 目录名是 subject 名词；不按 kind 建目录；禁止 `contract/`、`method/`、`design/`、`misc/`、`other/`、`shared/`。
- `project` 镜像 `project/`；`workspace`、`agent`、`git` 镜像职责 subject。
- 新 scope 必须是真实 subject；新增时在 `AGENTS.md` 登记；路径必须可机械推导。
- `rules/` 内所有规则都是 binding；非绑定内容放 `requirements/`。
- 优先用目录位置表达适用面；`applies_to`/访问字段只作为最后手段，且必须定义过期与校验。

## 目录模型

```text
AGENTS.d/
├─ requirements/                     # 非绑定输入：卡、索引、决策记录、历史
└─ rules/
   └─ workspace/                    # 公共根 scope
      ├─ layout.md                  # 全局目录规则
      ├─ naming.md                  # 全局命名规则
      ├─ access.md                  # 全局访问/安全规则
      ├─ requirement/               # requirement scope
      │  ├─ card.md                 # 卡头/字段
      │  ├─ status.md               # 状态生命周期
      │  ├─ batch.md                # batch/分组
      │  ├─ execution.md            # 执行项/勾选
      │  ├─ parallel.md             # 并行/冲突
      │  ├─ decision.md             # 决策记录格式
      │  └─ archive.md              # 归档
      ├─ document/                  # document scope
      │  ├─ lifecycle.md
      │  ├─ writing.md
      │  └─ archive.md
      ├─ agent/                     # agent 子 scope
      │  ├─ execution.md            # 执行 + workflow
      │  ├─ change.md
      │  ├─ diagnosis.md
      │  ├─ design.md
      │  └─ roles/                  # roles scope
      │     ├─ model.md             # 帽子模型
      │     ├─ write_scope.md       # 写范围
      │     ├─ independence.md      # 评审独立性
      │     ├─ lead/
      │     │  ├─ duties.md
      │     │  └─ access.md
      │     ├─ dev/
      │     │  ├─ duties.md
      │     │  └─ access.md
      │     ├─ review/
      │     │  ├─ duties.md
      │     │  └─ access.md
      │     └─ release/
      │        ├─ duties.md
      │        └─ access.md
      ├─ project/                   # project 子 scope；单数，镜像 project/
      │  ├─ architecture.md         # 栈/DB/API/单二进制
      │  ├─ structure/              # project 结构 scope
      │  │  ├─ layout.md            # 树/命名空间
      │  │  └─ naming.md            # 实体命名/ID
      │  ├─ manifest.md             # manifest 契约
      │  ├─ execution/              # 执行模型 scope
      │  │  ├─ workflow.md
      │  │  └─ task.md
      │  ├─ access/                 # 运行时访问 scope
      │  │  ├─ auth.md
      │  │  └─ ai.md
      │  ├─ tooling/                # 工具 scope
      │  │  ├─ validation.md
      │  │  └─ scaffold.md
      │  ├─ association.md          # 当前关联模型
      │  └─ module/
      │     └─ server/
      │        └─ bmc/
      │           ├─ backend.md
      │           └─ commands/
      │              └─ ipmi.md
      └─ git/                       # 独立 subject scope，必须是目录
         ├─ commit.md
         ├─ branch.md
         ├─ remote.md
         ├─ layout.md
         ├─ naming.md
         └─ access.md
```

- `git` 不是 `git.md`：Git 是 scope，规则是目录内的 `.md` 文件。
- `project` 用单数，和开发目录 `project/` 对齐；未来多项目再改为 `projects/<name>/`。
- 目录内没有 `.md` 不是错误：该 scope 只继承父 scope 规则。
- `rules/workspace` 是显式公共根，不扁平化；`rules/` 是维度容器，不直接放规则。
- 下面的树是示例，不是规则本身；新增目录按“通用规则”判定。
- 默认平铺；出现只作用于部分兄弟的规则时，按下面的分组示例插入中间 scope。

### 规则集不同时的分组示例

如果一条 workspace 规则只作用于 agent + project，不作用于 git，不要把三者继续放在同一父下；插入共同父 scope：

```text
rules/workspace/
├─ layout.md / naming.md / access.md   # 全量规则
├─ git/                                 # 只作用于 git
└─ work/                                # 只作用于 agent + project
   ├─ agent/
   └─ project/
```

- `work/` 只是示例名，必须换成真实共享 subject；不要用 `xxx1`、`xxx2`。
- 全量规则留在 `workspace/`；`work/` 规则只被 agent/project 继承。
- 路径随分组变化：`workspace/work/agent/...`、`workspace/work/project/...`；`git/` 不变。

## 规则文件收敛

- 不把 `spec/`、`design/` 按 1:1 搬成 rules；按 subject 是否是 scope 分配。
- 判定：目录 = scope；目录内 `.md` = 该 scope 的规则。一个 topic 是 scope，就当目录；不是 scope，就当 parent scope 的 `.md` 规则。
- 规则条数不是 scope 判定标准；条数只影响 scope 内的文件怎么拆。
- 如果某个目录只是把两条规则放一起、没有独立 subject 边界，它就不是 scope，应把规则文件放回 parent。
- `requirement` 是 scope：`rules/workspace/requirement/` 放 `card.md`、`status.md`、`batch.md`、`execution.md`、`parallel.md`、`decision.md`、`archive.md`。
- `document` 是 scope：`rules/workspace/document/` 放 `lifecycle.md`、`writing.md`、`archive.md`。
- `roles` 是 scope：`rules/workspace/agent/roles/` 放 `model.md`、`write_scope.md`、`independence.md`，下挂 `lead/`、`dev/`、`review/`、`release/` 子 scope；不再用 `roles.md` 把共享规则和 4 个角色混在一个文件里。
- `project`：
  - 规则文件（不是 scope）：`architecture.md`、`manifest.md`、`association.md`。
  - subject scope（目录）：`structure/`（layout + naming）、`execution/`（workflow + task）、`access/`（auth + ai）、`tooling/`（validation + scaffold）。
  - `server_acceptance.md` 是计划，不是 binding；回 requirements，不进 rules。
- `agent`：`execution.md` 承载原 execution + workflow；`change.md`、`diagnosis.md`、`design.md` 是 agent scope 的规则文件；`roles/` 是 scope。
- `workspace`：`layout.md`、`naming.md`、`access.md` 是 workspace scope 的规则文件；`requirement/`、`document/`、`git/` 是 scope。
- 文件数不是目标；scope 语义优先。规则条数只用于决定 scope 内是否再拆。

## scope 与规则

- scope = 目录；文件不是 scope，文件是规则。
- 规则作用于当前 scope 及其后代；子 scope 规则追加，不覆盖父规则。
- 同一条规则只写一处；共享规则上移到最近共同祖先，不建 `shared/`、`common/`。
- 部分兄弟：不要把规则集不同的兄弟放在同一父下；插入共同父 scope 分组，把子集规则放在分组上。
- 只把真正适用于全部后代的规则留在父级；子集规则放中间 scope；独立规则放子 scope。
- 树只能表达分层分组；任意重叠子集无法用单棵树表达时，选最近共同祖先（扩大适用面）或拆成多份，不用访问字段。
- 所有 `rules/` 内规则都是 binding；不写 mode、kind、source。

## 判定准则

- 规则放哪：所有后代都需要 → 最近共同祖先；只有某个子 scope 需要 → 该子 scope。
- 是否拆子 scope：AI 访问方式不同才拆；如果总是和父规则一起加载，就留在同一 scope，用多个 `.md` 文件。
- agent：共享帽子/写范围/独立性留 `agent/`；角色专属流程/权限拆到 `agent/<role>/`，因为 AI 只加载自己的角色。当前判定：拆。
- git：当前 `git/` 下平铺 `commit.md`、`branch.md`、`remote.md`、`access.md`；只有某类规则只在特定动作加载且体积足够时，才拆 `git/<action>/`。当前判定：不拆子目录。
- 部分兄弟：插入共同父 scope 分组，把子集规则放在分组上；不要放在同一父下靠访问字段。分组名必须是真实共享 subject，不是 `xxx1/2`。

## 继承与任务组合

- 继承：`workspace` 公共规则 → 所有子 scope；若分组，`workspace` → `work` → `agent/project`，`git` 直属。
- 组合：任何任务加载 `workspace` 公共规则 + `agent` 公共规则；再按目标、角色、动作加载相关子 scope。
- 子 scope 之间不互相继承：`git` 不继承 `project`，`project` 不继承 `agent`。

读取判定不是按任务名查表，而是按三个条件自上而下推导：

- 基线：`workspace/*.md` + `agent/*.md`。
- 目标：任务改哪个 project path → 读该 path 的 rules 祖先链。
- 角色：当前 hat → 读 `agent/<role>` 与 agent 公共规则。
- 动作：commit/push → `git/`；release → `release/`；archive → document/archive。
- 无目标命令（如 `/ops-status`）：只读基线 + 命令 skill，不加载 project scope。
- 判定输入：任务目标路径、当前 hat、任务动作；需求卡时用卡 `scope`/`owner` + 执行的命令。缺一项就停。

示例：做 project 模块 A：

```text
workspace 公共
+ agent 公共 + agent/<role>
+ project/module/.../A 的 rules 祖先链
+ git（如果本次要提交）
```

- 加载到的所有规则都按 binding 处理；规则冲突停下裁决。
- 若按分组示例调整，agent/project 路径加 `work/` 前缀；git 不变。
- `git` 独立，只在任务涉及 Git 时组合进来。

## 命名、目录、访问怎么拆

| 主题 | 公共规则 | 子 scope 规则 |
|---|---|---|
| 目录 | `workspace/layout.md` | `workspace/project/structure/layout.md`、`workspace/git/layout.md`；agent 写范围在 `roles/write_scope.md` |
| 命名 | `workspace/naming.md` | `workspace/project/structure/naming.md`、`workspace/git/naming.md`；agent 命名按需 |
| 访问 | `workspace/access.md` | `workspace/agent/roles/<role>/access.md`、`workspace/project/access/`、`workspace/git/access.md` |

- 公共规则适用于所有子 scope；子 scope 规则只适用于自身及后代。
- 访问规则跟着 subject 走，不建跨 subject 的全局 `access/` 目录；`project/access/` 是运行时访问 scope。
- 若分组，agent/project 的路径前加 `work/`；公共规则仍在 `workspace` 根。

## 文件头

```text
<!--
status: active
owner: dev
scope: workspace/project/module/server/bmc/commands
enforced_by: validator
updated: 2026-12-19
-->
```

- 必填：`status`、`owner`、`scope`、`updated`。
- `enforced_by` 可选，用于说明验证方式：validator、check、review、human。
- 不写 `mode`、`kind`、`source`；规则自包含。

## AI 读取协议

```text
1. 读 AGENTS.md
2. 读 rules/workspace/*.md + rules/workspace/agent/*.md
3. 由任务目标读 rules/workspace/project/<path>/*.md
4. 由 hat 读 rules/workspace/agent/<role>/*.md
5. 由动作读 rules/workspace/git/*.md（或其他动作 scope）
6. 所有加载到的规则都按 binding 处理
7. 规则冲突停下，不自行取舍
```

- `project` 路径由 manifest.path 机械映射：`project/module/server/bmc` → `rules/workspace/project/module/server/bmc`。
- `project` 全局规则放 `rules/workspace/project/*.md`。
- 具体 payload 文件的规则用同名 `.md`：`commands/ipmi.yaml` → `commands/ipmi.md`。
- 读取判定按对象/角色/动作推导，不按任务名查表；需求卡时用卡 `scope`/`owner` + 命令。缺目标、hat 或动作：停。
- 若按分组示例调整，把路径中的 `workspace/agent`、`workspace/project` 替换为 `workspace/work/agent`、`workspace/work/project`。

## AGENTS.md 缩减

- AGENTS.md 只保留：唯一入口、优先级、硬边界、路由、帽子声明、最小读写集。
- 详细放置、命名、角色细则、流程、Git 红线迁入 `rules/workspace/...`，AGENTS.md 只引用。
- 不复制规则正文；入口摘要只做导航。
- AGENTS.md 只做读取判定并指向 execution.md 与 rules；skill 由命令触发，不在入口展开。
- 目标结构：入口与优先级 → 硬边界 → 读取判定 → 帽子声明 → 默认流程链接 → 最小读写集。
- 验收：AGENTS.md 不重复 rules 正文；路由可解析；删掉的细节在 rules 有唯一落点。

### 审计

- 保留：唯一入口与读序；优先级；冲突/缺信息/未登记路径停止；写前声明 hat 的门禁；读取判定（条件式，不枚举任务/路径）；最小读写与证据。
- 迁出：
  - 帽子定义、角色列表、写范围、切换/独立性 → `rules/workspace/agent/roles/`；AGENTS.md 只留“写前声明 hat，未声明只读”。
  - 工作区根目录白名单、project 根固定、README/索引/第二入口禁令 → `rules/workspace/layout.md`。
  - Git 根、禁止子仓库、`git add` 限制、force push/reset/clean 限制 → `rules/workspace/git.md`。
  - 默认流程步骤 → `rules/workspace/.../workflow.md`；AGENTS.md 只留链接。
  - 归档不删除、聊天是证据等文档规则 → `rules/workspace/document/`。
- 删除：四类知识分工、design 方法 vs design 目录、当前 project 根快照、重复的角色/流程/红线正文。
- 修正：优先级链——requirements/decisions 是输入/变更依据，不是高于 active rules 的规范；manifest 是事实，必须满足 rules，不参与优先级。
- 工作区根：由 AGENTS.md 所在目录隐含，最多保留一行定位，不作为规则；Git 根归 Git 规则。

## 入口与 skill

- 入口分层：AGENTS.md = 全局入口；execution.md = 共享执行契约；skill = 命令适配器；requirement card = 任务输入；rules = 详细规则。
- skill 不是 AGENTS.md 的替代，也不是第二入口；它只在命令被调用时读，只保留本命令特有内容：输入校验、帽子、preflight、停止条件、输出。
- 如果 skill 只是复述 AGENTS.md/execution.md，应删除；038/040 已按此删除薄封装。
- 当前 5 个 skill 保留，但去重：preflight/门禁命令只在 execution.md 定义，skill 引用；review 检查清单只在 roles/validation 定义，skill 引用。
- `ops-build` 缺 YAML front matter（其余 4 个有），需验证发现机制；若依赖 front matter，这是入口缺陷。

## 读取 DAG 与 token

- 读取方向：AGENTS.md -> execution.md -> skill -> card -> rules scope chain。
- 读取判定不是枚举路径，而是自上而下推导：基线 → 目标祖先链 → 角色 → 动作；不读兄弟 scope。
- execution.md 的命令表是索引，不是“必须读 skill”的指令；skill 可以读 execution.md，不允许 execution.md 反向要求读 skill。
- skill 不读其他 skill；rules 不要求读 skill；rules 不写“先读 AGENTS.md”，只写“AGENTS.md 优先”。
- requirement card 只读一次；不链回会要求再读卡的规则。
- commands.yaml 与 execution.md 命令表只能有一个权威源；另一个生成或校验。
- 预算：AGENTS.md <= 50 行；skill <= 30 行；单个规则文件 <= 150 行；任何入口不复制其他入口正文。
- 检查：grep skill->skill、rule->skill；对“必读”关系做 DAG 检查，发现环即失败。

## 迁移映射

| 当前路径 | 目标路径 | 说明 |
|---|---|---|
| `AGENTS.d/agent/rules/roles.md` | `AGENTS.d/rules/workspace/agent/roles/` | 改成 scope：model/write_scope/independence + 4 个 role 子 scope |
| `AGENTS.d/agent/methods/*.md` | `AGENTS.d/rules/workspace/agent/*.md` | execution 承载 workflow；change/diagnosis/design 单文件 |
| `AGENTS.d/workspace/rules/git.md` | `AGENTS.d/rules/workspace/git/` | 改成目录；当前平铺 commit/branch/remote/layout/naming/access |
| `AGENTS.d/workspace/methods/document.md` | `AGENTS.d/rules/workspace/document/` | 改成 scope：lifecycle/writing/archive |
| `AGENTS.d/project/spec/manifest.md` | `AGENTS.d/rules/workspace/project/manifest.md` | project scope 的规则文件 |
| `AGENTS.d/project/spec/naming.md` | `AGENTS.d/rules/workspace/naming.md` + `.../project/structure/naming.md` | 公共命名 + project 结构/命名 scope |
| `AGENTS.d/project/spec/validation.md` | `AGENTS.d/rules/workspace/project/tooling/validation.md` | tooling scope |
| `AGENTS.d/project/spec/scaffold.md` | `AGENTS.d/rules/workspace/project/tooling/scaffold.md` | tooling scope |
| `AGENTS.d/project/spec/task.md` | `AGENTS.d/rules/workspace/project/execution/task.md` | execution scope |
| `AGENTS.d/project/spec/ai.md` | `AGENTS.d/rules/workspace/project/access/ai.md` | access scope |
| `AGENTS.d/project/spec/workflow.md` | `AGENTS.d/rules/workspace/project/execution/workflow.md` | execution scope |
| `AGENTS.d/project/design/association.md` | `AGENTS.d/rules/workspace/project/association.md` | project scope 的规则文件 |
| `AGENTS.d/project/design/server_acceptance.md` | `AGENTS.d/requirements/` | 只是计划，不是 binding；不迁入 rules |
| `AGENTS.d/requirements/method.md` | `AGENTS.d/rules/workspace/requirement/` | 改成 scope：card/status/batch/execution/parallel/decision/archive |
| `AGENTS.d/decisions/method.md` | `AGENTS.d/rules/workspace/requirement/decision.md` | 决策记录格式并入 requirement scope |
| `AGENTS.d/decisions/decision.md` | `AGENTS.d/requirements/decision.md` | 决策历史/理由，不绑定 |
| `AGENTS.d/project/archive/`、`AGENTS.d/workspace/archive/` | 各 scope 的 `_archive/` | 按需创建，不预建；历史不参与加载 |
| `AGENTS.md` 的放置/角色/流程/红线细则 | `AGENTS.d/rules/workspace/layout.md`、`.../agent/roles/`、`.../project/structure/`、`.../git/` | AGENTS.md 只留入口、优先级、硬边界、路由 |

- `project/spec/` 与 `project/design/` 不再作为分类目录；原文件按 binding 测试落到对应 scope。
- 迁移时同次全局替换路径引用，并搜索验证；旧路径迁移后删除，不保留双份。
- 不建空目录；`_archive/` 只有实际归档时才创建。

## 验收

1. `AGENTS.d/rules/workspace/` 存在；默认 `agent/`、`project/`、`git/` 为平级子 scope；出现子集规则时按分组示例调整；公共文件在 `workspace/` 根；不扁平化。
2. `git` 是目录，目录内有 `.md` 规则；不存在 `git.md`。
3. `project` scope 镜像 `project/` 目录；路径映射可脚本校验。
4. 不存在 `contract/`、`method/`、`design/`、`shared/`、`misc/`、`other/` 等分类目录；不存在 `mode`、`kind`、`source` 字段。
5. `requirements/` 只放卡、索引、决策记录、上下文；`requirements/method.md` 已迁入 `rules/workspace/requirement/`。
6. 规则文档写通用判定规则，不把当前目录清单当规则；新增目录可按规则判定。
7. `agent/roles/` 是 scope：共享 model/write_scope/independence + lead/dev/review/release 子 scope；不存在 `agent/roles.md`。
8. 迁移后旧路径不存在；不建空目录；`_archive/` 仅在有归档时创建。
9. `AGENTS.md` 只保留入口、优先级、硬边界、路由、帽子声明与最小读写；详细规则在 rules；路由可解析，`consistency.py --write` 与 `check.ps1` 通过。
10. `ops-*` skill 只保留命令特有内容；无 skill->skill、rule->skill；`ops-build` front matter 完整或 skill 删除。
11. 读取 DAG 无环：AGENTS.md -> execution.md -> skill -> card/rules；命令表只有一个权威源；token 预算符合。
12. AGENTS.md 不含任务→路径枚举表；读取判定按目标/角色/动作推导，缺一项即停。
13. 新卡包含 `hats`、多 `targets`、多 `actions`、`## 规则影响`、`## 读取判定`；scaffold 与 consistency 支持；旧卡按触碰迁移。
14. `done` 卡不迁移格式，归档到 `requirements/archive/`；`consistency.py` 能解析 archive 引用；index 只列 active；未完成卡不动。
15. 新卡有 `## 背景与原始要求`；硬约束保留原话/精确术语；`source` 只作指针；格式化不删除信息。
16. 一次沟通只产生需求卡（一张或多张），不产生额外 design/spec/decision 文档；跨卡决策进 `requirements/decision.md`，规则进 `rules/`。
17. 并行只允许同 batch 且无依赖、scope 不相交；同卡执行项默认串行；item-level 并行未支持前不启用。
18. `requirements/` 只留卡、index、decision 日志、archive；`requirement/`、`document/` 等规则在 rules；project 规则按收敛清单，不按 spec/design 1:1。
19. 目录是 scope，文件是所属 scope 的规则；scope 判定看 subject 边界，不看规则条数；`requirement/`、`document/`、`roles/` 等是 scope，`layout.md`、`naming.md`、`access.md` 等是规则文件。

## 执行项

- [x] 建立 `rules/workspace` 根规则与 requirement/document scope | owner=lead | 状态=done | 验收=layout/naming/access 与 requirement/document scope 落盘；旧 `requirements/method.md`、`decisions/method.md`、`workspace/methods/document.md` 删除
- [x] 迁移 agent 规则与 roles scope | owner=lead | 状态=done | 验收=`rules/workspace/agent/` 覆盖 execution/change/diagnosis/design + 4 角色 duties/access；不存在 `roles.md`
- [x] 迁移 project 与 git 规则并删除 spec/design 分类目录 | owner=lead | 状态=done | 验收=`rules/workspace/project/**`、`git/**` 存在；`project/spec`、`project/design` 不存在；server_acceptance 回 requirements
- [x] 重写 AGENTS.md 入口 | owner=lead | 状态=done | 验收=≤50 行、条件式读取判定、无任务→路径枚举表、全仓 § 引用可解析
- [x] 适配工具链与模板 | owner=dev | 状态=done | 验收=consistency 校验 rules 头/归档卡/design 指向；status 5 段可用；preflight 按卡 hats 校验；scaffold 生成新卡头
- [x] 收敛 5 个 ops skill | owner=lead | 状态=done | 验收=全部 ≤30 行、无旧路径、无 skill→skill；ops-build front matter 完整
- [x] 归档 closed 卡并跑门禁 | owner=lead | 状态=done | 验收=closed 卡进 `requirements/archive/`；index 只列 active；`check.ps1` 全绿

## 未决

- 分组 scope 的命名：`work` 只是示例；必须用真实共享 subject 命名，不能 `xxx1/2`。
- 任意重叠子集（如 agent+git、project+git 同时成立）无法用单棵树表达；遇到时停下裁决，不用访问字段。
- 现有 `spec/design` 中哪些是 binding、哪些只是背景：按“忽略它结果会不会错/不安全/不合规”逐条判定；这是迁移时的逐文件判断，不是模型问题。
- `commands.yaml` 与 `execution.md` 命令表谁是权威源：建议 execution.md 为人工命令面，commands.yaml 生成/校验；落地时定。
- 旧需求卡批量迁移到新字段的时机，以及 `hats` 是否强制：先改工具与模板，再按触碰迁移，避免一次性重写 40+ 卡。
- 同卡执行项是否引入 item-level `depends`/`scope`：当前建议不引入，需要并行时拆卡；若后续要同卡并行，再补调度工具。
- scope 边界与命名（`requirement`/`roles`/`project` 的 `structure`/`execution`/`access`/`tooling`）按 subject 和实际 AI 加载确认；规则条数只决定 scope 内是否再拆，不作为建目录理由。
- `ops-build` front matter 缺失是否导致不可发现：先验证，若影响命令入口则补 front matter 或删除 skill。

## 需求卡粒度与并行

- 一次沟通或一份需求初稿，最终只产生“需求卡”这一种需求文档：一张或多张。
- 一张卡装一个连贯意图；拆卡条件：独立验收、独立 owner/hats、独立生命周期、scope 可独立交付。
- 不要因为多 target/多 hats 拆卡；卡级用集合，执行项收窄。
- 设计、决策、背景、已否方案放卡内章节；跨卡决策进 `requirements/decision.md`；规则进 `rules/`，不是需求文档类型。
- 初稿文件是 L3 输入，提取后归档/删除，不进入治理文件类型。
- 跨卡并行：同 batch、无 `depends`、`scope` 不相交，可由 `status.py --group` 排到同一波次。
- 同卡执行项默认串行；当前 `consistency.py`/`status.py` 只支持 card-level `depends/scope`，没有 item-level 调度。
- 需要同卡并行：先给执行项加 `depends=`/`scope=` 并更新工具；否则拆成多张卡，不要假设可并行。
- dev/review/release 有自然顺序；review 必须独立 pass，不能和 dev 同一改动并行。

## 需求卡同步

- 一次沟通只产生需求卡类型文件（一张或多张），不额外生成 design/spec/decision 文档。
- 新卡卡头用 `hats`（集合，逗号分隔），不是单个 `hat`；`targets` 也是集合，`scope` 是可改路径集合。
- 卡级 `targets/hats/actions` 是任务包络；执行项用 `target=... | hat=... | action=...` 收窄到一次执行；AI 只加载当前执行项的集合。
- index 的“主 target”只用于展示分组，不用于读取判定；读取判定用全部 target 或执行项 target。
- 新卡增加 `## 规则影响`：列出新增/修改/删除的规则 scope；没有规则变化写“无”。
- 新卡增加 `## 读取判定`：目标、hats、动作；不写静态读取路径表，由 AI 按 scope 链推导。
- `design` 指向规则文件（新树下 design 是 binding rule），不再指向 `project/design/` 分类目录。
- 新卡增加 `## 背景与原始要求`：`### 原始表述`（含义性原话）、`### 背景`、`### 硬约束`、`### 已否方案`。
- `source` 只是来源指针，不代替原始要求；硬约束和验收必须能在卡内找到，不能只靠一句 source 概括。
- 格式化是加法，不是过滤器：内容放不进现有章节时，加 `## 其他约束` 或 `## 未决`，不能删信息。
- 硬约束保留精确术语（如 `SQLite3`、`禁止 README`、`单数 project`），不要把“必须”改写成“建议”。
- 验收必须逐条映射原始硬约束；原始要求与当前方案分开写，避免方案覆盖原始诉求。
- 旧卡不批量重写；按触碰迁移，`consistency.py` 过渡期同时接受新旧字段。
- 已完成卡（`done`）不迁移格式，直接 `mv` 到 `requirements/archive/`；未完成卡不动，由 human 统一安排。
- 归档前置：`consistency.py` 必须能从 archive 解析 decision/design 引用；index 只列 active；否则 decisions/design 引用会断。
- 迁移顺序：先改 `requirements/method.md`、`scaffold/template/requirement.md`、`consistency.py`，再让新卡生效。

## 关联

- `AGENTS.md` §2.3、§3。
- `AGENTS.d/requirements/method.md`。
- `AGENTS.d/agent/methods/design.md`。
- `AGENTS.d/project/spec/manifest.md`。
