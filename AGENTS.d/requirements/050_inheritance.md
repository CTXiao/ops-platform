<!--
status: accepted
owner: lead
batch: B29
labels: rules,inheritance,modules,global
priority: p1
hats: lead,dev,review
actions: design,implement,verify
targets: workspace,project
updated: 2026-12-22
depends: —
scope: AGENTS.d/rules/workspace/project/modules,AGENTS.d/rules/workspace/project/core,project/core/internal/build,project/core/internal/launcher,project/modules
source: human 2026-12-22：需要落实到父、子对象的、统一的、标准的
design: —
-->

# 父子对象继承标准

## 时间线

### R1 · 2026-12-22 20:25 · human

**原始表达（逐字）**

> 还有什么是要全局的，最好提前思考。
> - 需要落实到父、子对象的，统一的，标准的，

**归纳**

- 背景：模块已按 children 分层，但父子之间只约束 ID、parent、children，其余各写各的。
- 目的：把“父子必须一致”的部分提前定成全局标准。
- 要求：列出继承面与不可继承面，并给出可判定校验。
- 约束：子只能加严不能放宽；不新增关系模型；规则冲突停下裁决。

**AI 分析**

```json
{
  "basis": [
    "human：需要落实到父、子对象的、统一的、标准的",
    "project/modules 现存 11 个 module.json：server、server.bmc、service、service.mysql、cluster、cluster.k8s、cluster.k8s.cert/container/image/pod、os",
    "project/core/internal/build/validate.go 第 118-190 行：只校验 parent 存在、type=group、children 目录双向一致",
    "project/core/internal/build/scan.go 第 201-230 行：只校验 parent 与路径推导一致、children 非空去重",
    "project/core/internal/launcher/launcher.go 第 77-83 行：只校验 depends_on.modules 已启用，未校验父模块启用",
    "AGENTS.d/rules/workspace/project/core/log.md：日志已做到单一信封与 trace 树，可作为跨层一致性样板"
  ],
  "judgement": [
    "事实：15 个可继承面里，只有标识、命名空间、能力契约、审计、日志、规则 6 项有基础，其余 9 项无规则",
    "事实：父模块禁用时子模块仍可单独启用，launcher 未拦截",
    "推断：不强制的标准等于没有标准，三条可判定校验应先落地",
    "推断：配置合并与进度聚合需要算法决策，不能只写原则"
  ],
  "impact": [
    "AGENTS.d/rules/workspace/project/modules/inheritance.md（新增）",
    "project/core/internal/build/validate.go 与测试",
    "project/core/internal/launcher/launcher.go 与测试",
    "project/modules/**/module.json 的 parent/children 语义"
  ],
  "open": [
    "配置合并白名单键清单",
    "进度聚合是否带权重",
    "父禁用时子能否显式独立"
  ]
}
```

## 标准需求卡

```json
{
  "background": [
    "父子目前只强制三件事：ID 路径点分、parent 与目录一致、children 双向一致。",
    "分析确认的 15 个继承面：标识、命名空间、配置、能力契约、权限/确认、审计、进度聚合、状态机、错误码、关联 kind、日志/trace、规则、生命周期、文档/测试、页面片段。",
    "其中已有基础的 6 项：标识、命名空间、能力契约（部分）、审计、日志/trace、规则。",
    "完全缺失的 9 项：配置、权限/确认、进度聚合、状态机校验、错误码、关联 kind、生命周期传播、文档/测试、页面片段。",
    "明确不继承：子模块 entries 与实现、compatibility、私有能力实现与命令模板、fixtures 与测试。"
  ],
  "purpose": [
    "让父子在同一套标准下协作，子模块不能绕过父的约束。",
    "把原则变成 builder/launcher 可判定的校验。"
  ],
  "goals": [
    "写清 15 个继承面与 4 个不继承面。",
    "定义配置合并算法：父默认、子覆盖、白名单键、凭据与权限不可覆盖。",
    "定义进度聚合算法：子状态如何汇总为父状态，partial 与 failed 如何上传。",
    "定义权限继承：destructive 只能加严，父禁用时子默认不可用。",
    "builder 校验子 ID 前缀、父类型、父启用传播。",
    "每个节点规则引用继承规则，不重复定义。"
  ],
  "non_goals": [
    "不实现配置文件的解析与运行期合并。",
    "不实现页面片段挂载。",
    "不改对象模型与关联模型。"
  ],
  "hard_constraints": [
    "子模块只能加严父的约束，不能放宽。",
    "父模块禁用时子模块默认不可用，除非子显式声明独立且依赖满足。",
    "子模块 ID 必须以父 ID 加点为前缀，目录必须在父的 children 下。",
    "不新增第三套父子/依赖/服务环境关系模型。"
  ],
  "acceptance": [
    "新增 AGENTS.d/rules/workspace/project/modules/inheritance.md，覆盖 15 个继承面、4 个不继承面与三个算法。",
    "builder 拒绝子 ID 不以父前缀开头的 module.json，并有测试。",
    "launcher 拒绝启用子但未启用父的启动清单，并有测试。",
    "destructive 放宽在规则与编排步骤校验中可判定。",
    "go test ./... 与 python project/core/internal/build/check/consistency.py 通过。"
  ],
  "execution_items": [
    {
      "title": "编写父子继承规则",
      "owner": "lead",
      "status": "open",
      "hat": "lead",
      "action": "design",
      "acceptance": "inheritance.md 覆盖 15 继承面、4 不继承面、3 算法，consistency 通过",
      "target": "workspace"
    },
    {
      "title": "builder 校验子 ID 前缀与父类型",
      "owner": "dev",
      "status": "open",
      "hat": "dev",
      "action": "implement",
      "acceptance": "非法前缀与父类型错误被拒，测试覆盖",
      "target": "project"
    },
    {
      "title": "launcher 校验父模块启用",
      "owner": "dev",
      "status": "open",
      "hat": "dev",
      "action": "implement",
      "acceptance": "启用子但未启用父的清单被拒，测试覆盖",
      "target": "project"
    },
    {
      "title": "配置合并白名单",
      "owner": "lead",
      "status": "open",
      "hat": "lead",
      "action": "design",
      "acceptance": "规则列出可覆盖键与不可覆盖键，凭据与权限不可覆盖",
      "target": "workspace"
    },
    {
      "title": "进度聚合算法",
      "owner": "lead",
      "status": "open",
      "hat": "lead",
      "action": "design",
      "acceptance": "规则写明 partial/failed 上传规则与权重口径",
      "target": "workspace"
    },
    {
      "title": "同步规则到节点与读取判定",
      "owner": "lead",
      "status": "open",
      "hat": "lead",
      "action": "design",
      "acceptance": "AGENTS.md 读取判定与节点规则引用 inheritance.md，consistency 通过",
      "target": "workspace"
    },
    {
      "title": "节点规则引用继承规则",
      "owner": "lead",
      "status": "open",
      "hat": "lead",
      "action": "design",
      "acceptance": "各节点规则不重复定义继承面，只写增量",
      "target": "workspace"
    }
  ],
  "rounds": [
    {"id": "R1", "at": "2026-12-22 20:25", "actor": "human", "summary": "要求把父子对象的统一标准提前想清楚。"}
  ],
  "rejected_options": [
    {"option": "只写原则不加校验", "why_rejected": "不可判定的原则等于没有标准，父子仍会各自解释"},
    {"option": "父模块自动覆盖子模块全部配置与实现", "why_rejected": "抹掉子模块差异，违反 V5 的适配模型"}
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/project/modules/inheritance.md",
    "AGENTS.d/rules/workspace/project/manifest.md",
    "project/core/internal/build/validate.go",
    "project/core/internal/launcher/launcher.go"
  ],
  "open_questions": [
    "配置白名单键清单",
    "进度聚合是否带权重",
    "父禁用时子能否显式独立"
  ]
}
```