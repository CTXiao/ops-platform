<!--
status: done
owner: lead
batch: B21
labels: v5,framework,rules,migration
priority: p0
hats: lead,dev,review
actions: design,migrate,implement,verify,commit
targets: workspace,project
updated: 2026-12-22
depends: —
scope: AGENTS.d/rules/workspace/project,AGENTS.d/rules/workspace/agent,project,AGENTS.d/requirements
source: human 2026-12-21：V5 框架定稿，采纳并迁移
design: —
-->

# V5 框架采纳与迁移

## 时间线

### R1 · 2026-12-21 23:37 · human

**原始表达（逐字）**
> 补充V5版本 ，好好学：
> ```
> # V5 完整版：运维交接平台框架规则与结构要求
>
> > 本版为 V5 定稿版，替代 V4 归类版。内容以规则、原则、框架结构要求为主，不展开页面细节和代码实现。后续细化设计以本版为准。
>
> ---
>
> ## 一、背景与目的
>
> ### 1.1 原始背景
>
> 当前能力只是基于 BMC 的信息采集，但实际项目需要覆盖的范围远不止 BMC。对象包括但不限于：
>
> - 基础设施
> - 网络设备
> - OS
> - 基础服务
> - 中间件，至少 20+
> - OpenStack
> - Ceph
> - K8S
> - Kafka
> - NTP
> - Chrony
> - 集群及集群内状态运维
>
> 对象类型无法穷举，不能靠写死清单。这些维度相互交叉。复杂巡检和故障排查中存在：
>
> - Web 到后端到 DB 的交互
> - 并发、异步、模块化调用
> - 子查询或连续访问存储
> - 规则匹配
> - 对象、规则、IP、检查项之间的匹配
> - 跨服务、跨 Pod、跨数据库、跨底层存储的访问流程
> - 需要可视化流程和过程规则记录
>
> ### 1.2 使用场景
>
> 工具最终运行在 Linux 系统，不能联网。使用方是项目建设完毕、上线交接维阶段的接维方/运维经理。接维后作为日常工作平台，用于：
>
> - 无缝交接项目
> - 一键排查日志
> - 一键巡检
> - 快速信息检索
> - 关联信息检索，免手动翻文档
> - 故障快速定位
> - 深度巡检
> - 基础低危操作一键执行
>
> 核心目标：**提效、增速、标准化**。
>
> ### 1.3 框架目的
>
> V5 要建立的不是“再写一个采集工具”，而是一套能长期演进、适合 AI 开发、可离线单目录部署、运行时按需启动、包化扩展、全链路进度可见、唯一事实源的框架规则。它要回答：
>
> - 对象怎么注册
> - 能力和编排怎么分
> - 包怎么组织
> - 目录怎么服务 AI
> - 构建和启动怎么按需
> - 版本差异怎么兼容
> - AI 怎么接入
> - 进度怎么统一
> - 父模块和子模块怎么相互影响
> - 新增对象/厂商/场景怎么可持续管理
>
> ### 1.4 非目标
>
> - 不穷举对象清单
> - 不按模块拆微服务
> - 不要求每个模块独立数据库、独立前端、独立 main
> - 不默认做按需编译，首版只做运行时按需启动
> - 不把 AI 作为工具服务器运行依赖
> - 不把插件/场景作为并列技术实体
> - 不建多套父子/依赖/服务环境/节点 OS 关系模型
>
> ---
>
> ## 二、核心原则与硬规矩
>
> 1. **简化、共性优先**：对象关系只保留“对象类型 + 实例 + 关联”三个概念，不建多套关系模型。
> 2. **唯一事实源**：模块目录内 `module.json + api + rules + docs + tests` 共同构成唯一事实源；手册、检查项、规则、元数据同源；构建器校验一致性。
> 3. **事事有反馈**：任何执行动作必须产生进度事件；前端必须能下钻到动作级，不能只有总进度。
> 4. **包不升级底座**：包只依赖平台已声明扩展点，不要求底层升级；内置包与外部导入包同模型、同体验，只是交付方式不同。
> 5. **模块只依赖 `core/api`**：模块不能依赖 `core/internal`，由 Go `internal` 机制编译期强制。
> 6. **扩展点不是所有 public 方法**：扩展点必须是 `core/api/extension` 中声明并注册的契约，版本化、权限化、可审计、有超时/幂等/进度要求。
> 7. **跨模块只走契约/能力接口**：不直接 import 其他模块内部实现，不直接跨表。
> 8. **命名全局统一、常用词**：模块内统一使用 `api/backend/frontend/db/rules/commands/config/tests/docs/children/module.json`；不用 `submodules`、`contracts` 等生僻或暗示层级的词。
> 9. **目录为 AI 服务**：一个模块目录自包含边界、依赖、契约、测试、文档；AI 不需要全库乱翻。
> 10. **离线单目录部署**：不依赖现网 Python 环境，不安装 Satellite 类重软件；默认 Go 主平台 + 嵌入式存储/本地文件。
> 11. **AI 默认关闭、Web 客户端实现**：工具服务器不部署模型、不主动访问外部大模型；平台只提供只读查询/数据字典/对象能力目录；AI 只做信息提取、分析建议、生成查询/流程草案，不直接执行高危操作。
> 12. **默认全量编译 + 运行时按需启动**：首版不做按需编译；启动清单决定启用哪些模块和编排包；未启用不注册、不暴露 API、前端入口隐藏。
> 13. **默认不支持热插拔**：变更启动清单后重启生效；启动/加载过程也要有进度和结果反馈。
> 14. **层级不限但过深告警**：模块 `children/` 可递归任意层，默认 3 层告警，不硬限制。
> 15. **受管脚本/契约化脚本**：包可自带运行时并声明依赖，平台按声明和白名单校验执行；不依赖现网 Python 环境；命令走命令模板 + 参数校验 + 进度事件 + 审计。
>
> ---
>
> ## 三、术语收敛
>
> 正式只保留以下核心名词：
>
> | 名称 | 定位 | 说明 |
> |---|---|---|
> | **包（Package）** | 功能交付单元 | 分能力包/编排包；内置包与外部导入包同模型 |
> | **能力包** | 单模块能力原语 | 提供独立、契约明确、可超时重试、可上报进度的最小能力 |
> | **编排包** | 跨能力编排 | 内含 workflow 定义、路线、并发、分支、参数、规则、页面片段 |
> | **workflow** | 编排包内路线定义 | 不是包类型，是编排包的核心内容 |
> | **模块（Module）** | 目录和注册实体 | 包在工程上的承载形态，用 `module.json` 声明 |
>
> 废弃/弱化：
>
> - “插件”：只作为外部导入包的俗称，不作为正式技术实体。
> - “场景”：只作为编排包的业务用途描述，不作为技术实体。
> - “功能包”：与“包”重复，不用。
> - “submodules”：废弃，统一用 `children/`。
>
> ---
>
> ## 四、对象与能力模型
>
> ### 4.1 对象模型
>
> 采用三个概念，不穷举对象清单：
>
> - **对象类型注册表**：可扩展注册，如 `network_device`、`os`、`k8s_cluster`、`openstack_service`、`middleware`。
> - **对象实例**：具体服务器、网络设备、集群、服务实例；带厂商/型号/版本等属性。
> - **关联**：只保留一种关联关系，用于影响分析、检索和编排选择；不建多套关系模型。
>
> 对象类型不写死清单。新增对象类型走注册和目录声明，不靠聊天或人工记忆。
>
> ### 4.2 能力原语
>
> 单模块能力原语定义：**可独立调用、输入输出契约明确、可超时、可重试、可上报进度的最小能力单元**。例如：
>
> - DB 查询
> - API 访问
> - JSON 解析/过滤
> - 单节点采集
> - 单命令执行
> - 单规则匹配
> - 单对象信息读取
>
> 单模块可以有内部复杂逻辑，但对外是一个能力。
>
> ### 4.3 编排
>
> 当一件事无法由单个能力原语完成，需要跨模块、跨深度、并发、分支、重试、补偿、聚合、规则过滤、用户交互或可视化时，升为编排。编排不写基础采集/查询实现，只调用能力。
>
> ### 4.4 单模块与编排边界
>
> 判断标准不是“代码多不多”，而是：
>
> 1. 是否跨两个以上能力/对象？
> 2. 是否需要状态、并发、重试、补偿？
> 3. 是否需要用户交互或可视化？
> 4. 是否需要规则过滤和聚合判断？
>
> 满足任一项，优先编排；否则单模块能力。
>
> - **单模块**：DB 查询、API 访问、单节点采集、单命令执行、单规则匹配。
> - **编排**：巡检、故障排查、全量采集、K8S 证书替换、块存储订单异常排查、远程执行完整流程。
>
> ---
>
> ## 五、包模型
>
> 正式只保留：
>
> - **包（Package）**：功能交付单元，分能力包/编排包。
> - **能力包**：提供单模块能力原语。
> - **编排包**：提供 workflow 定义、路线、并发、分支、参数、规则、页面片段。
> - **workflow**：编排包内路线定义，不是包类型。
>
> 包内容 = 声明依赖 + 差异实现 + 编排定义（仅编排包）+ 页面片段 + 元数据。
>
> 包不自带完整前后端，不绕过平台进度、权限、审计、对象模型；页面片段必须挂在平台页面容器内。内置包与外部导入包同模型、同体验，只是交付方式不同。
>
> ---
>
> ## 六、目录树与唯一事实源
>
> ### 6.1 项目目录
>
> ```text
> project/
>   core/                 # 平台底座，按功能分层，不递归
>   modules/              # 能力包/模块树，用 children 递归
>   orchestrations/       # 编排包树
>   packages/             # 外部导入包，同结构
>   docs/                 # 唯一事实源索引/总手册
> ```
>
> ### 6.2 模块内统一目录
>
> ```text
> module/
>   module.json           # 包/模块声明
>   api/                  # 对外契约/接口定义
>   backend/              # 后端实现
>   frontend/             # 页面片段/组件
>   db/                   # 数据模型/migrations
>   rules/                # 规则、检查项、过滤
>   commands/             # 命令模板
>   config/               # 默认配置
>   tests/                # 测试/fixtures
>   docs/                 # 手册/卡片/检查项
>   children/             # 直接下级模块，可递归任意层
> ```
>
> 没有的层不建空目录。组合模块可只有 `module.json/api/rules/docs/children`，不强制空 `backend/frontend/db`。
>
> ### 6.3 父模块/子模块规则
>
> - 模块分 `group` 组合模块、`adapter` 厂商/型号/版本适配、`service` 功能模块；类型靠 `module.json` 声明，不靠目录名。
> - 模块 ID 用完整路径点分：`net`、`net.huawei`、`net.huawei.ce6800`。
> - 父模块影响只允许显式面：启动依赖、配置合并、命名空间、权限审计、进度聚合、公共规则/命令模板、扩展点版本、跨子模块访问。
> - 禁止反向依赖父模块内部实现、循环依赖、无限递归；层级不限但过深告警，默认 3 层告警。
> - 父模块禁用时子模块默认不可用，除非子模块显式声明可独立启用且依赖满足。
> - 编排包引用模块用完整模块 ID，不引用目录路径。
>
> ### 6.4 core 结构
>
> ```text
> core/
>   main.go
>   api/                  # 唯一公开契约，模块只能依赖这里
>     objects/
>     capabilities/
>     execution/
>     progress/
>     storage/
>     auth/
>     audit/
>     commands/
>     rules/
>     query/
>     extension/          # 扩展点契约：版本、权限、审计、超时、幂等、进度
>     errors/
>   internal/             # 平台实现，Go internal 强制模块不可依赖
>     launcher/
>     registry/
>     objects/
>     capabilities/
>     execution/
>     progress/
>     storage/
>     migrations/
>     auth/
>     audit/
>     commands/
>     rules/
>     scheduler/
>     query/
>     config/
>     logging/
>   frontend/             # 统一页面容器、进度树、权限入口、片段挂载
>   docs/
>   tests/
> ```
>
> 最小核心不可裁剪：启动器/清单、registry、objects、capabilities、execution/progress、storage、auth、audit、api/extension。`commands/rules/query/frontend` 默认保留、按需可裁剪。
>
> core 不按模块树递归，按功能分层；`modules` 才用 `children/` 递归。core 不写厂商命令、不写场景 workflow、不写业务页面。
>
> ---
>
> ## 七、module.json
>
> 定位：机器可读身份证 + 契约声明 + 构建/启动输入。只做声明和引用，不承载实现、长文档、密钥、实例信息、业务编排。
>
> 核心字段示例：
>
> ```json
> {
>   "schema_version": "1.0",
>   "id": "net.huawei",
>   "type": "adapter",
>   "version": "1.2.0",
>   "display_name": "华为网络设备适配",
>   "parent": "net",
>   "depends_on": {
>     "modules": ["net"],
>     "contracts": ["net.device@1.x"],
>     "platform": ">=1.0.0"
>   },
>   "provides": {
>     "capabilities": [
>       "net.device.get_version",
>       "net.device.get_serial",
>       "net.device.get_interfaces",
>       "net.device.get_vrf"
>     ]
>   },
>   "compatibility": {
>     "object_types": ["network_device"],
>     "vendors": ["huawei"],
>     "models": ["CE6800", "CE12800"],
>     "os_versions": ["V200R005*", "V200R019*"]
>   },
>   "entries": {
>     "backend": "backend/register.go",
>     "frontend": "frontend/index.ts",
>     "api": "api/",
>     "db": "db/",
>     "docs": "docs/"
>   },
>   "children": ["net.huawei.ce6800"]
> }
> ```
>
> 硬规则：
>
> - 能力 ID、契约 ID、模块 ID 全局唯一。
> - 构建器和启动器以 `module.json` 为唯一输入，不靠目录名猜。
> - 声明与实现不一致时构建失败，不静默通过。
> - 扩展字段放 `extension`，平台不解释。
> - 字段只增不删，删要升主版本。
> - 编排包也统一用 `module.json`，`type` 为 `orchestration`。
> - 具体命令字符串放 `commands/`，解析逻辑放 `parsers/` 或模块实现，大段规则放 `rules/`，页面代码放 `frontend/`，DB 结构放 `db/`，长文档放 `docs/`。
>
> 对 AI 的帮助：读 `module.json` 就知道边界、依赖、能力、入口、兼容范围；AI 只在模块目录内生成差异；生成后由构建器校验 schema、依赖、能力注册、fixtures；防止 AI 造假和跨目录乱改。
>
> 对长期迭代：契约版本化、依赖解析、按需启用、可替换并存、兼容性检查、构建裁剪、审计权限可追溯。
>
> ---
>
> ## 八、执行与进度模型
>
> 统一层级：
>
> **执行实例 → 阶段/模块 → 任务 → 动作**
>
> 动作下是否再有命令级/子动作作为可选扩展。
>
> 统一核心字段：
>
> - 执行 ID
> - 父 ID
> - 节点类型
> - 节点名称
> - 状态
> - 开始/结束时间
> - 耗时
> - 进度
> - 输出摘要/输出引用
> - 错误码/错误信息
> - 重试次数
> - 目标对象
> - 操作人
> - 审计关联
>
> 统一核心状态：
>
> - 待执行
> - 执行中
> - 成功
> - 失败
> - 超时/卡住
> - 跳过
> - 重试中
>
> 扩展状态纳入第一版：
>
> - 部分成功
> - 等待人工确认
> - 已取消
>
> 人工交互纳入第一版进度模型：等待确认、暂停、继续、取消都作为执行状态/事件处理，前端可见、可审计。
>
> 类型特性放 `extension/payload`，如命令退出码、巡检规则命中、K8S Pod 列表、DB 查询行数摘要。前端统一进度树展示核心字段，点击详情按节点类型渲染扩展内容。
>
> 卡住判定支持超时、心跳丢失、无输出阈值。命令级动作也必须产生进度。进度事件同时关联审计事件。
>
> ---
>
> ## 九、版本兼容矩阵
>
> 版本矩阵针对被管理对象，不是工具自身和部署 OS。维度：
>
> **对象类型 × 厂商 × 版本 × 能力 × 命令模板 × 规则**
>
> - 弱相关：统一输出 schema、公共默认模板、公共规则；差异用覆盖。
> - 强相关：适配器/专用命令模板/专用解析器放厂商、型号、版本子模块。
> - 包声明依赖的对象类型和版本范围；匹配不到适配器明确失败，不猜命令。
> - 工具自身版本、部署 OS 单独做“运行环境兼容声明”。
>
> ---
>
> ## 十、AI Web 客户端规划
>
> - AI 是 Web 客户端侧实现，不依赖工具所在服务器的 AI 访问和能力。
> - 工具服务器不部署模型、不主动访问外部大模型。
> - 平台提供只读查询 API、数据字典、对象能力目录给前端；前端提取平台数据，由浏览器端调用外部大模型或浏览器端 AI 能力。
> - AI 默认关闭。
> - AI 只做信息提取、分析建议、生成查询/流程草案，不直接执行高危操作。
> - 离线无模型时平台功能完全不依赖 AI；后期有计算服务器可切本地模型，但 V5 以 Web 客户端为主。
> - AI 开发层面：`module.json + api + tests/fixtures + docs` 构成小上下文；AI 只能依赖 `core/api` 契约，不能改 `core/internal`，不能把厂商分支写进 core。
> - 本版不细化合规开关、脱敏、审计字段规则。
>
> ---
>
> ## 十一、技术栈与部署
>
> - 主平台：Go 单二进制/运行时按需启动，单目录部署，一键解压/注册服务；不安装 Satellite 类重软件。
> - 存储：默认 SQLite/本地文件 + 索引；不强制 MySQL/PostgreSQL；统一存储接口，模块不直接连库、不直接跨表。
> - 规模：100/500/1000 节点以内，嵌入式存储足够。
> - 受管脚本/契约化脚本：声明解释器/运行时、依赖、超时、权限、工作目录隔离、环境变量白名单、输出捕获、审计、是否允许联网、是否允许写系统目录；命令走命令模板 + 参数校验 + 进度事件；不依赖现网 Python 环境。
> - 包可自带运行时并声明依赖，平台按声明和白名单校验执行；具体运行时清单后续按包类型扩展，不在 V5 写死。
> - Python 不作为主运行时；需要 Python 的包自带运行时或明确声明依赖。
>
> ---
>
> ## 十二、构建与启动模型
>
> - 默认：**全量编译 + 运行时按需启动**；首版不做按需编译。
> - 后端一个 Go module/workspace，模块 `backend/` 是 package；主程序按注册清单加载；不允许多个独立 main。
> - 前端统一页面容器 + 模块 `frontend/` 片段，统一打包；不做多 SPA。
> - DB 统一迁移器按模块依赖顺序执行 migrations；模块只提供 migration。
> - API 契约统一扫描注册；编排只引用能力 ID。
> - 构建器扫描 `module.json`，解析依赖/版本/启用清单，生成后端注册清单、收集前端片段、migrations、api schema、命令模板/解析器/docs 资源，输出单目录产物 + 启动清单。
> - 启动顺序：读清单校验依赖 → 初始化存储/迁移 → 权限/审计 → 对象/能力注册 → 模块后端注册 → 前端片段注册 → 编排包注册 → 启动服务。
> - 缺依赖、循环依赖、版本不满足启动失败并给出可见原因；可选依赖可降级/禁用；启动/加载过程有进度和结果反馈；默认不支持热插拔。
> - 未启用模块不注册、不暴露 API、前端入口隐藏；编排包不可启用。
>
> ---
>
> ## 十三、关键场景样例
>
> ### 13.1 网络设备 net
>
> `net` 组合模块定义统一能力契约：版本、序列号、接口、VRF；厂商子模块 `huawei/h3c/ruijie` 放命令模板、解析器、测试；型号/版本可再下级覆盖。编排只调 `net.device.get_version` 等能力，平台按对象厂商/型号/版本路由。AI 只在厂商目录生成差异，构建器跑契约测试和 fixtures 回放。
>
> ### 13.2 K8S 证书替换
>
> 作为编排包：检查 → 备份 → 替换 → 重启 → 验证 → 回滚。涉及 K8S 对象、节点、OS、BMC 关联，通过对象关联检索；多集群用实例 ID。单模块能力包括证书检查、备份、替换、重启、验证；编排包目录含 `workflow/`、`rules/`、`docs/`、`frontend/` 片段。执行进度按四层展示。
>
> ### 13.3 块存储订单异常
>
> 作为编排包：输入关键字段 → 检索工作流涉及服务/DB/存储 → 查询日志 → 规则过滤 → 聚合判断 → 输出页面。可视化流程结构作为编排包内容的结构化定义，前端渲染只读图和进度树；规则/过滤记录放编排包 `rules/` 和 `docs/`。不写基础查询实现。
>
> ### 13.4 远程执行命令/脚本
>
> 单条命令执行是能力包；完整远程执行是编排包：目标选择、权限校验、内容确认、执行、进度、结果、审计、可能的人工确认。脚本执行走受管脚本通道。
>
> ### 13.5 三个 K8S 查询
>
> `k8s.image.list`、`k8s.pod.status`、`k8s.container.info` 作为能力；单集群单查询是能力包；多集群汇总/巡检是编排包。当前目录结构可容纳，内置与外部导入同模型。
>
> ---
>
> ## 十四、V5 定稿状态
>
> 已关闭确认项：
>
> 1. 进度模型特殊状态：部分成功、等待人工确认、已取消纳入第一版。
> 2. 人工确认/暂停/继续/取消纳入第一版进度模型。
> 3. AI 合规开关、脱敏、审计字段细化规则：本版不展开。
> 4. 模块层级过深告警阈值：默认 3 层，告警不硬限制。
> 5. 按需编译：首版不做，只做运行时按需启动。
> 6. 受管脚本允许包自带运行时并声明依赖，平台校验执行。
>
> V5 作为框架规则与结构要求的定稿版。后续细化设计以本版为准，不再改动骨架；如需变更，走扩展点评审和版本升级。
> ```

**归纳**

- 背景：现有平台只覆盖 BMC 采集，实际需要覆盖基础设施、网络、OS、中间件、OpenStack、Ceph、K8S 等无法穷举的对象；交维方需要一个离线、可长期演进、全链路可见的日常工作平台。
- 目的：建立一套适合 AI 开发、离线单目录部署、运行时按需启动、包化扩展的唯一事实源框架，回答对象注册、能力与编排分层、包组织、目录服务 AI、构建启动、版本兼容、AI 接入、进度统一、父子模块影响等根本问题。
- 要求：对象只保留类型/实例/关联；包分能力包与编排包；模块用 module.json 声明并支持 children 递归；core 分 api/internal/frontend；执行分执行实例/阶段/任务/动作四层；builder 以 module.json 为唯一输入生成注册清单与单目录产物；AI 在 Web 客户端侧、默认关闭；受管脚本声明运行时。
- 约束：模块只依赖 core/api；能力/契约/模块 ID 全局唯一；声明与实现不一致构建失败；字段只增不删；包不升级底座；离线单目录；不做热插拔；首版只做运行时按需启动。

**AI 分析**

```json
{
  "basis": [
    "human R1：V5 完整版全文，含背景、15 条硬规矩、术语、对象/能力、包模型、目录树、module.json、四层进度、兼容矩阵、AI Web 侧、技术栈、构建启动、场景与定稿项",
    "AGENTS.d/rules/workspace/project/layout.md 第 9-21 行：V4 根为 core/module/flow/tooling/conf/data/bin，manifest 与规则目录 1:1",
    "AGENTS.d/rules/workspace/project/manifest.md 第 27-59 行：00_manifest.json 必填字段、description 规则、schema 校验；第 58 行仍写未知字段直接失败",
    "project/core/registry/loader.go 第 53-101 行：只索引 path 与 feature，仅校验非空 ID 与重复 ID/path，未使用 parent/kind/dimensions/workflow",
    "project/core/api/router.go 第 23-26 行：能力清单、任务创建、SSE；POST /tasks 不校验 capability",
    "git show b8d5c85 与 057ce70：validate.py/check.ps1 于 2026-12-20 删除，仅恢复三份 JSON Schema，未恢复执行器",
    "project/tooling/check/consistency.py 第 144-163 行：project 与 rules 目录 1:1 镜像；第 116-141 行基于 git ls-files",
    "AGENTS.d/rules/workspace/project/flow/workflow.md 与 project/flow/*/workflow.yaml：workflow 仅声明，runtime 没有加载入口",
    "project/core/shell 与 core/cmd：V4 独立 SPA 与 cmd 入口；V5 改为 core/frontend 与 core/main.go"
  ],
  "judgement": [
    "事实：V5 是换模型，不是 V4 增量；包/模块/编排/能力/对象替代实体/维度/feature，module.json 替代 00_manifest.json，四层执行替代三层",
    "事实：当前 manifest 的多数字段没有消费者，能力清单只用于展示，任务创建不校验能力；规则声称的执行契约并未接线",
    "事实：schema 执行器已被有意删除，manifest.md 的未知字段失败表述与现状冲突，属于规则未随删除更新",
    "推断：若直接沿用 V4 的 1:1 规则镜像与 docs 禁令，V5 的 modules 递归树、packages、project/docs 都无法落地，必须先改治理规则",
    "推断：V5 要求模块 backend 为 Go package 且只依赖 core/api，现有 Python 采集脚本必须改写；受管脚本只作为包声明的运行时通道",
    "推断：V5 的 module.json 是构建/启动输入，schema 门禁应由 builder 承担，而不是恢复独立的 validator 脚本"
  ],
  "impact": [
    "AGENTS.d/rules/workspace/project/layout.md 与 naming.md：根目录、命名空间、context、ID 规则全部重写",
    "AGENTS.d/rules/workspace/project/manifest.md：改为 module.json 契约与 builder 校验",
    "AGENTS.d/rules/workspace/project/flow/workflow.md：改为编排包与 workflow 定义",
    "AGENTS.d/rules/workspace/project/core/*：api/internal/frontend 分层、四层进度、AI Web 侧、存储接口",
    "AGENTS.d/rules/workspace/project/module/storage.md 与 tooling/scaffold/scaffold.md：模块存储边界、builder/scaffold",
    "project/ 全树：core/module/flow/tooling/conf/data/bin 迁往 core/modules/orchestrations/packages/docs 与运行目录",
    "project/tooling/check/consistency.py：docs 退役检查、目录镜像、module.json 校验入口",
    "AGENTS.md：project 根白名单与读取判定随 V5 调整"
  ],
  "open": [
    "平台版本声明放 core/module.json 还是根 platform.json",
    "构建产物与启动清单放 bin/conf 还是独立 dist 目录",
    "Go module 根放 project 还是 go.work 多模块",
    "auth 的本地关闭开关保留并补审计，还是删除",
    "project/docs 由人工维护还是 builder 生成"
  ]
}
```

### R2 · 2026-12-21 23:48 · human

**原始表达（逐字）**

> 1\2\3\4\6\7\8 确认
> 5、build的做法确认
> 9、不要过度太，直接go
> 10、统一一下吧，不太复杂，除非存在必要行，

**归纳**

- 背景：V5 十项待澄清点已逐项回复，需要锁定为可执行的迁移决策。
- 目的：消除目录、能力唯一性、docs、平台版本、执行层级、运行目录、builder、Python 去留、commands/parsers 的歧义。
- 要求：第 1/2/3/4/6/7/8 点按提议确认；build 按确认的做法；模块实现直接改 Go，不做 Python 过渡；commands 与 parsers 统一，保持简单。
- 约束：不引入不必要的复杂度；只有在确有必要时才拆分或增加目录。

**AI 分析**

```json
{
  "basis": [
    "human R2：1/2/3/4/6/7/8 确认；5 build 做法确认；9 直接 go；10 统一",
    "R1 AI 分析列出的十项未决：能力 ID 唯一性、modules/module、packages 与 orchestrations、project/docs、builder 落点、平台版本、执行层级、data/bin/conf、Python 去留、commands/parsers",
    "project/tooling/scaffold/scaffold.py 第 29-38 行：core/module/flow 的 context 集合硬编码，与 layout.md 重复",
    "AGENTS.d/rules/workspace/requirement/batch.md：B06+ 单组 landing，组内按 depends/scope 排序"
  ],
  "judgement": [
    "决策锁定：契约 ID 归 group，adapter 用实现声明，唯一性约束契约；根目录统一 modules；packages 可含两类包，按 type 分流；project/docs 与模块 docs 合法；core 版本在 core 声明；四层固定为执行实例/阶段/任务/动作；data/bin/conf 作为非包运行目录白名单",
    "决策锁定：builder 放在 core/internal/build，由主程序 build 子命令调用，不新增独立 main，符合 V5 单 main 约束",
    "决策锁定：现有 8 个 Python 采集能力直接改写为 Go package，不做受管脚本过渡；V5 的受管脚本通道保留给未来外部包",
    "决策锁定：固定目录只用 commands，不单列 parsers；解析逻辑随命令模板放 commands 或模块实现，避免目录膨胀",
    "推断：B21 作为 V5 采纳总卡，后续 B22-B28 按骨架、core、执行、存储、构建、编排、清理拆分，避免一张卡跨太多验收"
  ],
  "impact": [
    "AGENTS.d/requirements/049_v5framework.md：锁定决策写入标准需求卡",
    "project/tooling/scaffold/scaffold.py：context 集合与 module.json 模板重写",
    "project/core：main.go、api/internal/frontend、build 子命令与 builder",
    "project/modules 与 project/orchestrations：现有 module/flow 迁移目标",
    "project/tooling/check/consistency.py：docs、镜像、module.json 校验"
  ],
  "open": [
    "平台版本文件最终命名与位置",
    "构建产物与启动清单的最终目录",
    "Go module 根与 go.work 的取舍",
    "auth 本地关闭开关的去留",
    "project/docs 的生成责任"
  ]
}
```

### R3 · 2026-12-22 00:08 · human

**原始表达（逐字）**

> 确认，保持默认。

**归纳**

- 背景：B21 卡列出的五个默认值需要 human 确认后才能进入骨架迁移。
- 目的：把平台版本、构建目录、Go module、auth 开关、docs 责任一次性锁定，避免 B22 反复。
- 要求：五项全部按提议默认执行；不再新增选项。
- 约束：默认值写入标准卡后，后续批次不得自行更改；确需变更走新轮次。

**AI 分析**

```json
{
  "basis": [
    "human R3：确认，保持默认",
    "B21 标准卡 open_questions 五项：platform.json、bin+conf、project/go.mod、auth 关闭开关、docs 人工维护",
    "AGENTS.d/rules/workspace/project/layout.md 与 manifest.md 当前仍为 V4 结构"
  ],
  "judgement": [
    "五项默认锁定为：project/platform.json；bin 产物与 conf 启动清单；project/go.mod 单 module；auth 关闭开关保留并补审计；project/docs 人工维护",
    "B22 只需落骨架与 module.json 规则，不需要再讨论目录归属",
    "B22 与后续批次仍按单卡执行，避免跨组依赖"
  ],
  "impact": [
    "AGENTS.d/requirements/049_v5framework.md",
    "AGENTS.d/rules/workspace/project/layout.md",
    "AGENTS.d/rules/workspace/project/naming.md",
    "AGENTS.d/rules/workspace/project/manifest.md",
    "project/platform.json"
  ],
  "open": []
}
```

## 标准需求卡

```json
{
  "background": [
    "V5（R1）定稿：包/能力包/编排包/模块/能力/对象/四层进度/构建启动清单/AI Web 侧，替代 V4 归类版。",
    "仓库仍为 V4：project 根为 core/module/flow/tooling/conf/data/bin，25 个 00_manifest.json、8 个 feature、2 个 workflow（project/core/registry/loader_test.go 第 10-21 行）。",
    "validate.py 与 check.ps1 已在 b8d5c85 删除，057ce70 只恢复 schema；manifest.md 的未知字段失败无执行器。",
    "R2 确认 1/2/3/4/6/7/8；build 按确认做法；模块直接改 Go；commands 与 parsers 统一。"
  ],
  "purpose": [
    "以 V5 作为后续框架与细化设计的唯一基线，支撑 AI 开发、离线单目录部署、运行时按需启动与长期演进。",
    "消除 V4 的 manifest 语义漂移、存储口径不清、命名空间与入口歧义、docs 禁令与文档诉求冲突。"
  ],
  "goals": [
    "重写 project 根与模块目录：core/modules/orchestrations/packages/docs，节点统一用 module.json 1.0。",
    "core 分层：core/api 唯一契约、core/internal 实现、core/main.go 入口、core/frontend 统一页面容器。",
    "模块实现统一 Go package；契约 ID 归 group，adapter 声明实现；模块与能力 ID 全局唯一。",
    "执行与进度改为执行实例、阶段、任务、动作四层，覆盖重试中、部分成功、等待人工确认、已取消。",
    "对象模型统一为类型注册表、实例、唯一关联；模块经统一存储接口，不直连库、不跨表。",
    "builder 以 module.json 为唯一输入，生成注册清单、启用清单、迁移顺序与单目录产物。",
    "编排包承载 workflow 与页面片段，只调用能力；packages 支持外部导入，与内置同模型。",
    "AI 只在 Web 客户端侧，服务器不访问外部模型，默认关闭；平台只提供只读查询与能力目录。"
  ],
  "non_goals": [
    "不穷举对象清单，不按模块拆微服务。",
    "不要求每个模块独立数据库、独立前端、独立 main。",
    "首版不做按需编译，只做运行时按需启动。",
    "不做热插拔；改启动清单后重启生效。",
    "不把 AI 作为服务器运行依赖，本版不细化合规、脱敏、审计字段规则。",
    "不建多套父子、依赖、服务环境、节点 OS 关系模型。",
    "不保留 V4 的 module/flow/tooling 旧根与 00_manifest.json。"
  ],
  "hard_constraints": [
    "模块只能依赖 core/api，core/internal 由 Go internal 编译期强制。",
    "契约与模块 ID 全局唯一；adapter 可同名声明实现并单独登记，同一模块内能力 ID 不得重复。",
    "module.json 的 extension 可选；entries 至少一项，允许 backend/frontend/api/db/docs/workflow。",
    "module.json 是构建与启动唯一输入；声明与实现不一致时构建失败。",
    "module.json 字段只增不删，删字段必须升主版本。",
    "包不升级底座；扩展点必须经 core/api/extension 注册并版本化、权限化、可审计。",
    "离线单目录部署，默认 Go 主平台加 SQLite 或本地文件，模块不依赖现网 Python。",
    "进度事件必须到动作级并与审计关联；未启用模块不注册、不暴露 API、前端入口隐藏。",
    "docs 只做手册、索引与检查项，不复制 rules 正文；工作区唯一入口仍是 AGENTS.md。",
    "平台版本声明放 project/platform.json；构建产物放 bin/，启动清单与本地配置放 conf/。",
    "Go module 根为 project/go.mod 单 module；不引入 go.work。",
    "auth 本地关闭开关保留，必须写审计；仅限本地，禁止部署启用。",
    "project/docs 由人工维护；builder 只生成能力目录，不生成手册正文。"
  ],
  "acceptance": [
    "python project/core/internal/build/check/consistency.py 退出 0，requirements/index.md 含 049 且无 stale。",
    "project 根只剩 core/modules/orchestrations/packages/docs 与白名单构建运行文件，旧 module/flow/tooling 根不存在。",
    "25 个 00_manifest.json 全部转为 module.json，builder 校验通过，旧文件为 0 个。",
    "builder 对声明与实现不一致的样例返回非 0，并输出缺失项。",
    "modules 导入 core/internal 时 go build ./... 失败。",
    "执行与进度表含 execution/stage/task/action 四层，状态枚举覆盖 V5 全部状态。",
    "未启用模块不出现在 API 能力清单与前端入口；启动清单缺依赖时启动失败并给出原因。",
    "模块 backend 为 Go package，运行不依赖 Python；受管脚本仅按包声明运行。",
    "project/docs 与模块 docs 可被 consistency 扫描且不报 retired path。",
    "core 无外部模型调用；AI 默认关闭，能力目录只读。"
  ],
  "execution_items": [
    {
      "title": "重写 project 骨架与 module.json 规则",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "acceptance": "layout/naming/module.json 规则替换 V4 结构规则，经 review 无 blocker",
      "target": "workspace"
    },
    {
      "title": "core 分层与 main.go 迁移",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "acceptance": "core/api、core/internal、core/frontend、core/main.go 就位，go build ./... 通过",
      "target": "project"
    },
    {
      "title": "四层执行与进度模型",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "acceptance": "schema 含 execution/stage/task/action，状态与事件字段覆盖 V5 并有过测试",
      "target": "project"
    },
    {
      "title": "对象类型/实例/唯一关联模型",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "acceptance": "schema 含 object_type/asset/association；core/api/storage 契约；store 实现与测试；规则同步；go test 通过",
      "target": "project"
    },
    {
      "title": "25 个 manifest 转 module.json",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "migrate",
      "acceptance": "旧 00_manifest.json 为 0；现有 16 个 module.json 通过 builder，能力 8 个",
      "target": "project"
    },
    {
      "title": "builder 与单目录产物",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "acceptance": "builder 解析依赖与启用清单，声明实现不一致时非 0 退出并列出缺失",
      "target": "project"
    },
    {
      "title": "IPMI Go 能力（能力契约 + 采集）",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "acceptance": "core/api/capabilities 契约含 retry/progress；IPMI 解析与注册通过测试，密码只走 env；能力数 7",
      "target": "project"
    },
    {
      "title": "其余模块能力 Go 化",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "acceptance": "k8s/mysql/blockstorage 能力以 Go 实现并注册，Python 载荷清零",
      "target": "project"
    },
    {
      "title": "B28b2 IPMI associate 与能力接线",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "acceptance": "associate Go 能力经 storage 关联 asset；能力注册进 launcher；runtime/HTTP 可执行并出进度/审计；module.json 恢复 associate",
      "target": "project"
    },
    {
      "title": "编排包与外部包",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "acceptance": "orchestrations 与 packages 均以 module.json 声明，builder 能注册并按能力 ID 引用",
      "target": "project"
    },
    {
      "title": "AI 改为 Web 客户端侧",
      "owner": "dev",
      "status": "done",
      "hat": "dev",
      "action": "implement",
      "acceptance": "core 无外部模型调用，AI 默认关闭，前端只取只读能力目录",
      "target": "project"
    },
    {
      "title": "docs 与治理清理",
      "owner": "lead",
      "status": "done",
      "hat": "lead",
      "action": "design",
      "acceptance": "project/docs 与模块 docs 放行，README 删除，镜像检查改为 children 与目录一致性",
      "target": "workspace"
    },
    {
      "title": "V5 验收与独立评审",
      "owner": "review",
      "status": "done",
      "hat": "review",
      "action": "verify",
      "acceptance": "全部验收项有命令与结果证据，review 报告无 blocker",
      "target": "project"
    }
  ],
  "rounds": [
    {"id": "R1", "at": "2026-12-21 23:37", "actor": "human", "summary": "V5 定稿全文输入：包/模块/编排/能力/对象、四层进度、module.json、构建启动、AI Web 侧。"},
    {"id": "R2", "at": "2026-12-21 23:48", "actor": "human", "summary": "确认 1/2/3/4/6/7/8，build 按确认做法，模块直接 Go，commands 与 parsers 统一。"},
    {"id": "R3", "at": "2026-12-22 00:08", "actor": "human", "summary": "确认五项默认值：platform.json、bin+conf、project/go.mod、auth 保留补审计、docs 人工维护。"}
  ],
  "rejected_options": [
    {"option": "保留 V4 的 00_manifest.json 与 module/flow 根，只做字段补齐", "why_rejected": "与 V5 的 module.json、modules 递归树、orchestrations 根冲突，会形成第二真相源"},
    {"option": "先保留 Python 采集脚本作为受管脚本过渡", "why_rejected": "R2 明确直接 go，且 V5 要求模块 backend 为 Go package"},
    {"option": "恢复独立 validate.py 作为 schema 门禁", "why_rejected": "V5 要求 builder 以 module.json 为唯一输入并在构建期失败，独立校验器会成为第二入口"},
    {"option": "继续保留 project/tooling 作为 V5 一级根", "why_rejected": "V5 根目录固定为 core/modules/orchestrations/packages/docs，工具应落在 core/internal/build 或白名单构建目录"}
  ],
  "rule_impact": [
    "AGENTS.d/rules/workspace/project/layout.md",
    "AGENTS.d/rules/workspace/project/naming.md",
    "AGENTS.d/rules/workspace/project/manifest.md",
    "AGENTS.d/rules/workspace/project/flow/workflow.md",
    "AGENTS.d/rules/workspace/project/core/architecture.md",
    "AGENTS.d/rules/workspace/project/core/ai.md",
    "AGENTS.d/rules/workspace/project/core/api/task.md",
    "AGENTS.d/rules/workspace/project/core/internal/runtime/task.md",
    "AGENTS.d/rules/workspace/project/core/frontend/task.md",
    "AGENTS.d/rules/workspace/project/core/internal/store/association.md",
    "AGENTS.d/rules/workspace/project/module/storage.md",
    "project/core/internal/build/check/consistency.py",
    "AGENTS.d/rules/workspace/project/core/build.md",
    "AGENTS.d/rules/workspace/project/modules/storage.md",
    "AGENTS.d/rules/workspace/project/orchestrations/workflow.md",
    "project/core/internal/build/",
    "project/core/internal/build/check/consistency.py",
    "AGENTS.md"
  ],
  "plan": [
    "B21 采纳与决策锁定（本卡）；B22 骨架与 module.json；B23 core 分层；B24 执行与进度；B25 存储与对象；B26 builder 与启动；B27 编排包与外部包；B28 docs 与治理清理。",
    "B28 清理旧 task/task_node/task_step/task_event 表；B24 保留不删。",
    "能力执行链路：POST /api/v1/executions 带 capability_id 异步执行，四层进度+SSE+审计；associate 确定性 ID 幂等。",
    "每批一张卡，scope 不相交；同组按 depends 串行，review 独立 pass。",
    "B21 完成后先改规则，再动 project 树；project 树迁移与规则变更同批验收。"
  ],
  "open_questions": []
}
```