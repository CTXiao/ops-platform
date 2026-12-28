<!--
status: active
owner: lead
scope: workspace/project/core/frontend
enforced_by: review
updated: 2026-12-28
confirmed_by: human
-->
# 前端术语

| 概念 | UI | 代码/API | 禁止 |
|---|---|---|---|
| 对象实例 | 对象 | `object`（UI），`asset`（API 旧名） | 资产 |
| 对象类型 | 对象类型 | `object_type` | 类型、维度 |
| 身份 | 身份 | `identity_key` | 主键 |
| 关系 | 关系 | `relation`（UI），`association`（API 旧名） | 关联、边 |
| 关系语义 | 关系语义 | `semantics` | `kind` |
| 对象分类 | 资源 / 组织位置 / 配置证据（声明值） | `category` / `category_title` / `category_order` | 前端硬编码分组 |
| 对象工作区 | 对象清单 / 对象地图 | `objects` 视图 + `objectMode` | 独立地图菜单 |
| 功能分类 | 采集 / 初始化 / 基线等（manifest 声明值） | `category` / `category_title` / `category_order` | 前端分类表 |
| 适用对象 | 声明对象类型显示名 | `subject_types` | 自定义标签云 |
| 受众 | tool / reference / internal（manifest 声明值） | `audience` | 前端推断用户角色 |
| 功能定义 | 平台功能 | `functions` + `platformTab=functions` | 工作区功能菜单 |
| 编排定义 | 平台编排 | `orchestrations` + `platformTab=orchestrations` | 工作区编排画布 |
| 注册表 | 平台注册表 / 声明台账 | `registry` + `platformTab=registry` | 工作区资料 |
| 动作场景 | 接维 / 项目内作业（声明值） | `action_scope: onboarding / project` | 前端按 ID 判断归位 |
| 项目内作业 | 作业 | `actions` 视图 | 全局功能运行页 |
| 运行面板 | 运行整条编排 | `runOpen` / `WorkflowRunPanel` | 平台定义页直接执行 |
| 清单 | 对象清单 | `objectMode=list` | 对象列表页、资产台账 |
| 地图 | 对象地图 | `objectMode=map` | 关系全图、独立地图路由 |
| 基数 | 基数 | `cardinality` | 数量 |
| 维度 | 维度 | 视图概念，无代码实体 | `dimension` 实体/目录 |
| 视角 | 视角 | `perspective`（前端配置） | 镜头、维度 |
| 模块 | 模块 | `module` | 插件 |
| 包 | 包 | `package` | 功能包 |
| 能力 | 能力 | `capability` | 功能 |
| 配方 | 配方 | `recipe` | 脚本 |
| 编排 | 编排 | `workflow` | 场景 |
| 执行 | 执行记录 | `execution` | 任务 |
| 阶段 | 阶段 | `stage` | 步骤 |
| 任务 | 任务 | `task` | 子任务 |
| 动作 | 动作 | `action` | 步骤 |
| 证据 | 证据 | `artifact`（执行证据）；`evidence`（落地观测证据） | 附件、推断 |
| 时间线 | 时间线 | `timeline` | 日志 |
| 声明 | 声明 | `declared` | 配置 |
| 发现 | 发现 | `discovered` | 采集 |
| 校验 | 校验 | `verified` | 确认 |
| 漂移 | 漂移 | `drifted` | 变更 |
| 缺失 | 缺失 | `missing` | 丢失 |
| 交接 | 交接 | `handover` | 交付 |
| 基线 | 基线 | `baseline` | 快照 |
| 接维 | 接维 | `onboarding` | 初始化（作为首页/阶段名） |
| 片段 | 片段 | `fragment` | 组件 |
| 槽位 | 槽位 | `slot` | 挂载点 |
| 平台能力 | 平台能力 | `platform` + 声明数据 | 工作区工具 |
| 项目组合 | 项目 | `projects` 集合与 `ProjectSummary` | 当前项目总览 |
| 项目接维 | 接维 / 落地 | `GET /projects/{id}/landing` | 项目仪表盘 |
| 落地范围 | 实际落地范围 | 由证据与已确认候选形成 | 用户预选清单、平台能力全集 |
| 观测证据 | 证据 | `evidence` | 凭据、附件 |
| 目标侧凭据 | 凭据 / 目标侧账密 | `access_credential` | 平台登录账号、明文密码 |
| 接入配置 | 接入配置 | `access` + `range_types` | 目标种子、采集参数 |
| 网段/范围 | 范围 | `access_range` / `cidr` | 目标地址、扫描范围 |
| 接入计划 | 计划预览 | `OnboardingPlan` / `onboarding_plan` | 编排草稿 |
| 接入运行 | 接入运行 | `onboarding` 根 Execution | 采集步骤、单条动作 |
| 临时凭据 | 临时凭据 | `reusable=false` + `expires_at` | 可复用账密 |
| 候选 | 候选 / 待确认 | `candidate.status=candidate` | 已落地对象 |
| 未匹配 | 未匹配 | `candidate.status=unmatched` | 忽略、自动归为通用资源 |
| 落地状态 | 待确认 / 已确认 / 过期 / 漂移 / 缺失 | `landed / confirmed / stale / drifted / missing` | 由任意对象或基线数量推断完全落地 |
| 项目工作区 | 项目工作区 | `objects / actions / patrol / access / executions` + `SideNav` | 指挥台同级菜单 |
| 准备度 | 落地缺口与更新 | 按项目真实证据与配置计算 | 假阶段、本地估算、虚构百分比 |
| 视图 | 视图 | `view` | 页面 |
| 范围 | 范围 | `scope` | 租户 |
| 项目 | 项目 | `project` | 工程 |
| 设计令牌 | 全局字体/字号/间距/壳层变量 | `tokens.css` + CSS custom properties | 本地零散字号、外链字体 |
| 应用壳层 | 顶部栏 + 主区域 + 可选紧凑 Dock | `AppShell` / `.app-shell` | 各页面独立壳、装饰性 Footer |
| 同屏接入工作台 | 凭据、网段、接入运行三栏同时可见 | `AccessConfigPanel` 三栏 + 下方次级上下文 | 三选一页签、展开全部凭据卡片 |
| 项目工作区入口 | 项目工作区 | `enterWorkspace` / `resolveWorkspaceProjectId`；URL `project` → 上次使用 → 首个项目 | 只藏在指挥台按钮、硬编码首个项目 |
| 页面页头 | 单行页面标题页头 | `PageHeader` + `--page-header-height` | 眉题、介绍段、重复页头 |
| 系统主题 | 随系统明暗 | `prefers-color-scheme` + `tokens.css` Dark 覆盖；`color-scheme: light dark` | 手动主题开关、局部暗色覆盖 |

- API 的 `asset`、`association` 是旧名别名，UI 不再使用；破坏性重命名另开卡。
- `dimension` 只作 UI 文案，不作代码实体、目录或表。
- 新术语先改本表，再改 UI/API/rules。

| 概念 | UI | 代码/API | 禁止 |
|---|---|---|---|
| 凭据内部标识 | 不展示 | 后端生成的 `Credential.Name`（JSON `-` 不暴露） | 前端名称输入/展示、客户端生成名称 |
| 凭据类型短名 | 后端 `title` | `/access/catalog` 的 `credential_types[].title` | 前端本地映射、附加 type_id、重复/空 title |
| 项目配置迁移包 | 导出项目 / 导入项目 | `POST /projects/{id}/exports`、`POST /projects/imports`、口令加密的 `.opsproj` | 前端拼包/解包/加解密、明文密钥、自动覆盖 |
| 系统主题 | 随系统明暗 | `prefers-color-scheme` + `tokens.css` Dark 覆盖；`color-scheme: light dark` | 手动主题开关、局部暗色覆盖 |
| 不展示说明 | 无 | 只保留数据/状态/计数/字段标签/操作、错误/告警、确认/高危/只读、安全与格式约束 | 注释、备注、补充、说明、字段描述、AI 记录、空状态说明 |
