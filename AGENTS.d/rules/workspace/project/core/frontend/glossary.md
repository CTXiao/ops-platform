<!--
status: active
owner: lead
scope: workspace/project/core/frontend
enforced_by: review
updated: 2026-12-25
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
| 运行面板 | 运行整条编排 | `runOpen` / `WorkflowRunPanel` | 常驻节点表单、独立运行页 |
| 清单 | 对象清单 | `objectMode=list` | 对象列表页、资产台账 |
| 地图 | 对象地图 | `objectMode=map` | 关系全图、独立地图路由 |
| 基数 | 基数 | `cardinality` | 数量 |
| 维度 | 维度 | 视图概念，无代码实体 | `dimension` 实体/目录 |
| 视角 | 视角 | `perspective`（前端配置） | 镜头、维度 |
| 指挥台 | 指挥台 | `view=command`（默认根视图） | 总览页、阶段首页、项目菜单项 |
| 项目工作区 | 项目工作区 | `view=functions / objects / flows / executions / registry` + `SideNav` | 指挥台同级菜单 |
| 准备度 | 数据落地条件 | 由项目真实对象计数推导 | 假阶段、本地估算 |
| 视图 | 视图 | `view` | 页面 |
| 范围 | 范围 | `scope` | 租户 |
| 项目 | 项目 | `project` | 工程 |
| 模块 | 模块 | `module` | 插件 |
| 包 | 包 | `package` | 功能包 |
| 能力 | 能力 | `capability` | 功能 |
| 配方 | 配方 | `recipe` | 脚本 |
| 编排 | 编排 | `workflow` | 场景 |
| 执行 | 执行 | `execution` | 任务 |
| 阶段 | 阶段 | `stage` | 步骤 |
| 任务 | 任务 | `task` | 子任务 |
| 动作 | 动作 | `action` | 步骤 |
| 证据 | 证据 | `artifact` | 附件 |
| 时间线 | 时间线 | `timeline` | 日志 |
| 声明 | 声明 | `declared` | 配置 |
| 发现 | 发现 | `discovered` | 采集 |
| 校验 | 校验 | `verified` | 确认 |
| 漂移 | 漂移 | `drifted` | 变更 |
| 缺失 | 缺失 | `missing` | 丢失 |
| 交接 | 交接 | `handover` | 交付 |
| 基线 | 基线 | `baseline` | 快照 |
| 接维 | 接维 | `onboarding` | 初始化 |
| 片段 | 片段 | `fragment` | 组件 |
| 槽位 | 槽位 | `slot` | 挂载点 |

- API 的 `asset`、`association` 是旧名别名，UI 不再使用；破坏性重命名另开卡。
- `dimension` 只作 UI 文案，不作代码实体、目录或表。
- 新术语先改本表，再改 UI/API/rules。
