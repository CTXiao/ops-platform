<!--
status: done
owner: dev
batch: B54
labels: runtime,orchestration,concurrency,frontend
priority: p1
hats: lead,dev,review
actions: design,implement,verify,commit
targets: project,workspace
updated: 2026-12-25
depends: 082
thread: 082
scope: project/core,project/modules,project/orchestrations,AGENTS.d/rules/workspace/project/core,AGENTS.d/rules/workspace/project/modules,AGENTS.d/rules/workspace/project/orchestrations
source: human 2026-12-25：完成接入配置、目标侧多凭据、类型化网段、并发一次性接维与模块来源归属讨论
design: —
-->

# 异步并发接入编排与一次性执行

## 时间线

### R1 · 2026-12-25 21:42 · human

**原始表达（逐字）**

> # 新需求讨论：
> ”完成接入配置“：
> - 凭据类型有IPMI、OS、服务、网络设备、各种web页面
> - 凭据每一种类型可能有多个账密
> - 凭据对于有的集群来说，可能需要在采集过程中从现网获取信息自动分析记录。
> - 网段也分IPMI、网络设备、物理机OS、虚拟机OS
> - 网段可以单行多个，可以一行一个，可以不带掩码，可以带掩码
> - 接维编排 这里相对来说太麻烦了，特别是填写内容还是一个一个的，
> - 接维编排 每一个重视可以并发的，相互之间也是可以并发的
> - 采集最好是一件执行，而不是每次分过多步骤然后一个一个手动点击

**归纳**

- 背景：当前接入配置与接维编排逐项录入、逐步推动，配置形态不足以承载多凭据、多类型网段和并发采集。
- 目的：把接入配置补完整，并把接维采集收敛成一次可并发执行的任务。
- 要求：凭据按类型支持多账密与运行时自动发现；网段分为 IPMI、网络设备、物理机 OS、虚拟机 OS 四类，支持单行/多行与有无掩码；编排内与编排间可并发；采集一次执行完成。
- 约束：—

**AI 分析**

```json
{
  "basis": [
    "R1：目标侧凭据、类型化网段、并发编排和一次性采集。",
    "project/core/api/core_functions.go：凭据只有 name/kind/secret_ref，目标只有单地址与自由文本 kind。",
    "project/core/frontend/src/components/CommandCenter.vue：接入配置为逐条表单，接维编排需要选动作并填写内部输入。",
    "project/core/api/orchestration_runs.go：步骤按拓扑排序串行执行，首错即终止。"
  ],
  "judgement": [
    "事实：现有凭据、目标与编排能力停留在原型，不能满足批量配置与并发接入。",
    "推断：需要项目级声明式接入配置、真实凭据保管边界、类型化范围以及并发执行引擎，而非仅优化表单。"
  ],
  "impact": [
    "接入配置数据模型、加密保管、API 与指挥台页面",
    "runtime 与 orchestration 运行器的并发、异步和聚合状态",
    "模块声明与来源投影"
  ],
  "open": [
    "账密保管方式",
    "多账密关系",
    "网段无掩码语义与协议范围",
    "运行时自动发现凭据的来源",
    "自动化确认门",
    "首期真实采集协议范围"
  ]
}
```

### R2 · 2026-12-25 21:56 · human

**原始表达（逐字）**

> - 账密保管：加密解密
> - 前者
> - 无掩码就是/32的单节点，不含起止范围和ipv6
> - 这个到时候你就知道了，我没给的就是你要自己找的比如openstack
> - 嗯
> - 晚点我给你ip清单，你去现网看有哪些

**归纳**

- 背景：human 对首轮未决口径逐项确认。
- 目的：冻结凭据保管、多账密关系、网段语法、发现方式和自动化确认边界。
- 要求：账密由平台加密解密；同类型多账密是不同设备/范围各有专用并显式绑定；无掩码即 /32 单节点，不支持起止范围与 IPv6；运行时自动发现凭据待拿到 IP 清单后到现网确认，如 OpenStack；接受常规自动、基线批量或策略自动、高危人工确认。
- 约束：自动发现不要求 human 预先穷举系统清单。

**AI 分析**

```json
{
  "basis": [
    "R2：加密解密；前者；无掩码 /32、无起止范围与 IPv6；到时现网发现；确认自动化边界；稍后提供 IP 清单。",
    "R1：多凭据与采集执行诉求。",
    "project/core/frontend/src/components/CommandCenter.vue：基线确认当前为逐对象点击。"
  ],
  "judgement": [
    "事实：human 已冻结关键业务口径。",
    "事实：具体现网采集与发现适配依赖后续 IP 清单和只读查看结果，不应在当前阶段猜测厂商、端口或凭据来源。"
  ],
  "impact": [
    "平台内置加解密与主密钥边界",
    "凭据显式绑定、无默认轮换",
    "IPv4/IPv4 CIDR 规范化和批量解析",
    "自动采集/评估与人工确认策略"
  ],
  "open": [
    "IP 清单及现网实际系统与入口"
  ]
}
```

### R3 · 2026-12-25 22:07 · human

**原始表达（逐字）**

> 补充：
> - 我刚刚提到的账密，都是踩季线王欢纪念馆要用到的，不是登陆工具平台
> - 网段分割可以是各种逗号、空格、换行、|   而且这些都可以混起来放在一个输入框里面
> - 信息来源，都别前端自己创建，而是在底层关联到模块、子模块、孙、、等等

**归纳**

- 背景：human 补充凭据用途、网段分隔和来源归属。
- 目的：避免把目标侧凭据混入平台登录，并确保输入与来源由后端模块体系统一承载。
- 要求：账密是采集目标环境使用的目标侧凭据，不是登录工具平台的账号；网段分隔允许多种逗号、空格、换行和 |，可在同一输入框任意混用；信息来源不得由前端创建，必须由底层关联到模块、子模块、孙模块等声明。
- 约束：插件式模块层级是来源与类型的唯一权威，前端只消费后端注册信息。

**AI 分析**

```json
{
  "basis": [
    "R3：目标侧凭据而非平台登录；分隔符含各种逗号、空格、换行与 |；来源由底层模块/子模块/孙模块关联。",
    "project/core/api/auth.go 与 core_functions.go：平台登录身份与 system.credential 资产是两条不同语义。",
    "project/core/frontend/src/components/CommandCenter.vue：证据来源此前由前端自由填写。",
    "project/core/internal/registry/loader.go：模块节点具备 ID、Parent、Version、Functions、Capabilities。"
  ],
  "judgement": [
    "事实：目标侧采集凭据必须独立于平台登录身份与授权模型。",
    "事实：来源若允许前端或任意字符串填写会产生第二事实源。",
    "推断：类型、来源、采集能力与模块路径应从注册表投影，并由执行上下文自动写入来源引用。"
  ],
  "impact": [
    "target credential 与平台 auth 隔离",
    "统一批量解析器与后端规范化",
    "注册表模块路径、声明类型与来源引用",
    "能力执行时自动记录来源"
  ],
  "open": [
    "IP 清单与实际采集协议"
  ]
}
```

### R4 · 2026-12-25 22:11 · human

**原始表达（逐字）**

> 没问题，开始执行

**归纳**

- 背景：human 确认前述全部口径并授权开始执行。
- 目的：将讨论收敛为正式需求卡并进入实现、验证、独立评审与提交。
- 要求：创建 082、083、084 三张连续需求卡，计入 B54 并开始执行。
- 约束：按 lead→dev→review 流程；真实现网采集与发现适配待 IP 清单后补做，不虚构现场结果。

**AI 分析**

```json
{
  "basis": [
    "R4：human 明确开始执行。",
    "R1-R3：接入配置、并发编排与来源归属的全部已确认口径。",
    "AGENTS.d/rules/workspace/requirement/card.md：human 确认后建卡，建卡即 accepted；连续卡复制同一时间线。",
    "git status：dev 分支 HEAD 94083c1，工作区干净。"
  ],
  "judgement": [
    "事实：需求已收敛，可建立 082-084 连续卡并启动平台层实现。",
    "事实：IP 清单尚未提供，现网只读核对与具体适配不提前执行。"
  ],
  "impact": [
    "新增 082、083、084 需求卡并重生成索引",
    "先完成接入配置与凭据保管，再完成并发接入运行，最后完成运行时凭据发现契约"
  ],
  "open": [
    "等待 human 提供 IP 清单以开展现网只读核对"
  ]
}
```

## 标准需求卡

```json
{
  "background": [
    "R1：接维编排逐个填写、逐个手动点击太麻烦；步骤与编排之间都应可并发；采集应一次执行。",
    "R2：human 确认常规采集、关联、基线评估自动；基线默认批量人工确认、可按项目开启证据充分自动确认；破坏性/写操作始终人工。",
    "R4：human 授权开始执行，现网采集适配待 IP 清单。",
    "代码事实：orchestration_runs.go 串行执行步骤且首错终止；runtime/engine.go 使用固定 stage-1/task-1/action-1 且不支持同执行并发聚合；CommandCenter.vue 需要选择单条 onboarding 动作并填内部输入。"
  ],
  "purpose": [
    "把接维从人工逐步操作变成一次声明式运行，并让不同步骤、目标与编排真正并行、可观察、可恢复。"
  ],
  "goals": [
    "把编排运行器改为异步、并发且可恢复的 DAG 执行：单次提交返回一个根执行，独立步骤与分支可并行，多个编排可同时运行。",
    "根执行包含按步骤和采集目标展开的阶段/任务/动作；每个任务独立状态与错误，部分失败上传为 partial，不因一个独立目标失败终止其他目标。",
    "支持按项目接入配置与模块声明自动生成接维计划，用户一次点击即可启动；运行参数来自配置、模块与上游输出，不要求手填内部参数。",
    "支持重跑失败或新增目标，已完成且无需重跑的任务跳过；并发受全局与单目标限额约束，同一目标写操作互斥。",
    "指挥台一次性接入面板展示预览、一次启动、单根执行进度、目标级失败下钻与重跑；项目内作业仍通过现有动作入口运行但共享并发 DAG 运行器。"
  ],
  "non_goals": [
    "不为完成本卡而虚构网络采集结果或提前扫描未提供的 IP 范围。",
    "不把普通采集步骤设为人工确认；只有声明的高危/写操作或策略要求的基线确认需要人工。",
    "不在本卡实现具体网络设备/Web/OpenStack 采集适配器。",
    "不以多个不关联的顶层执行冒充一次接入运行。"
  ],
  "hard_constraints": [
    "根执行与任务执行必须有明确 project_id，节点 ID 唯一且可持久化并发状态。",
    "计划输入只来自接入配置、模块声明与上游输出；前端不得创建来源或内部采集参数。",
    "独立任务失败不得静默丢失或伪装成功；聚合状态必须真实反映 partial/failed/cancelled。",
    "多个编排并发执行不得全局串行化；同一目标写操作必须互斥，限速/并发上限不得突破。",
    "人工确认策略与高危确认不可被自动执行绕过。"
  ],
  "acceptance": [
    "真实并发回归：两个无依赖动作以栅栏证明执行区间重叠；同一时刻启动的两个编排均能重叠运行，不被全局锁串行化。",
    "单根执行回归：一次接维提交只创建一个根执行，步骤/目标映射为阶段、任务、动作；每个节点有唯一 ID，SQLite 中并发两个执行互不覆盖。",
    "聚合与恢复回归：故障注入使部分任务失败、其他任务继续，根状态为 partial；失败项可重跑，已完成项跳过；全失败为 failed、取消为 cancelled；同一目标写操作为互斥。",
    "自动化策略回归：普通采集/关联/评估不需人工确认；策略要求的确认门未被绕过；破坏性动作仍需确认。",
    "浏览器验收：指挥台预览并一次启动接入，单页显示根执行进度与失败下钻，无逐动作手填表单；项目内动作仍可异步运行并显示结果。",
    "门禁：go test -count=1 ./...、go vet ./...、npm run build、consistency.py 全部通过；独立评审无 blocker。"
  ],
  "execution_items": [
    {
      "title": "定义并发编排运行、聚合与重跑契约",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "target": "workspace",
      "acceptance": "更新 workflow、执行接口与进度界面规则：异步提交、DAG 并发、任务级状态、partial 聚合、幂等重跑与确认门；规则与代码实现一致并经 consistency.py 校验。"
    },
    {
      "title": "重构 runtime 支持唯一节点、多任务并发与聚合状态",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "提供可构建多阶段/多任务/动作执行的 runtime；节点 ID 全局唯一；同一执行中并发动作互不覆盖状态且聚合为 success/partial/failed 等；并发进度、取消、超时、日志/审计与 SQLite 持久化回归通过。"
    },
    {
      "title": "实现异步并发编排运行器与一键接维计划",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "POST 运行立即返回根执行；独立 step 分支并行，多个编排同时运行；按接入配置与模块声明生成接维计划并一次启动；失败项可筛出并按原计划重跑，成功且未变化的项跳过；测试用并发栅栏和故障注入证明并发、partial、重跑与项目隔离。"
    },
    {
      "title": "改造指挥台一次性接入与执行进度界面",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "target": "project",
      "acceptance": "指挥台不再逐条选择 onboarding 动作和手填内部输入；提供接入计划预览、一次启动、根执行状态/目标级失败/重跑入口；项目内作业复用并发运行器并能看到进度；npm build 与浏览器回归通过。"
    },
    {
      "title": "并发接入独立评审与门禁",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "target": "project",
      "acceptance": "独立评审核验并发真实性、状态聚合、重跑/确认/隔离与界面证据，给出无 blocker 结论。"
    }
  ],
  "rounds": [
    {
      "id": "R1",
      "at": "2026-12-25 21:42",
      "actor": "human",
      "summary": "背景：当前接入配置与接维编排逐项录入、逐步推动，配置形态不足以承载多凭据、多类型网段和并发采集。"
    },
    {
      "id": "R2",
      "at": "2026-12-25 21:56",
      "actor": "human",
      "summary": "背景：human 对首轮未决口径逐项确认。"
    },
    {
      "id": "R3",
      "at": "2026-12-25 22:07",
      "actor": "human",
      "summary": "背景：human 补充凭据用途、网段分隔和来源归属。"
    },
    {
      "id": "R4",
      "at": "2026-12-25 22:11",
      "actor": "human",
      "summary": "背景：human 确认前述全部口径并授权开始执行。"
    }
  ],
  "rejected_options": [
    {
      "option": "只把现有表单改成批量样式或在前端维护来源/类型枚举",
      "why_rejected": "不能解决加密保管、项目隔离、模块声明来源与并发执行根因，会产生第二事实源。"
    }
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/access.md",
    "AGENTS.d/rules/workspace/project/core/api/capabilities.md",
    "AGENTS.d/rules/workspace/project/core/api/task.md",
    "AGENTS.d/rules/workspace/project/orchestrations/workflow.md",
    "AGENTS.d/rules/workspace/project/core/frontend/task.md"
  ],
  "read_decision": {
    "targets": [
      "project",
      "workspace"
    ],
    "hats": [
      "lead",
      "dev",
      "review"
    ],
    "actions": [
      "design",
      "implement",
      "verify",
      "commit"
    ]
  },
  "open_questions": [
    "模块声明自动采集器的具体协议映射在 IP 清单核对后补充；本卡以通用声明和测试夹具验证执行机制。"
  ],
  "plan": [
    "把编排运行器改为异步、并发且可恢复的 DAG 执行：单次提交返回一个根执行，独立步骤与分支可并行，多个编排可同时运行。",
    "根执行包含按步骤和采集目标展开的阶段/任务/动作；每个任务独立状态与错误，部分失败上传为 partial，不因一个独立目标失败终止其他目标。",
    "支持按项目接入配置与模块声明自动生成接维计划，用户一次点击即可启动；运行参数来自配置、模块与上游输出，不要求手填内部参数。",
    "支持重跑失败或新增目标，已完成且无需重跑的任务跳过；并发受全局与单目标限额约束，同一目标写操作互斥。",
    "指挥台一次性接入面板展示预览、一次启动、单根执行进度、目标级失败下钻与重跑；项目内作业仍通过现有动作入口运行但共享并发 DAG 运行器。"
  ]
}
```
