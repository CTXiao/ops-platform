<!--
status: active
owner: lead
updated: 2026-12-20
confirmed_by: human
-->
# 决策

跨需求决策的单一来源，只记录难回滚、会被再次问到的选择。局部取舍写需求卡 `## 决策`；记录规则与状态机见 `AGENTS.d/rules/workspace/requirement/decision.md`。

- 状态：`pending` 已决定未落地；`landed` 已写入规则/代码；`superseded` 被新决策取代；`withdrawn` 从未落地即放弃。
- 只追加：推翻旧决策时新增一行并标旧行 `superseded`，不改旧行内容。
- `来源需求` 必须是已存在的需求号；禁止 `platform` 之类笼统来源。
- `target` 取 `agent`、`project`、`workspace`，逗号分隔；每行至少一个。
- ID 四位补零，按创建顺序递增；不重排、不复用。

| ID | 日期 | target | 决策 | 理由 | 被否方案 | 落点 | 状态 | 来源需求 | 备注 |
|---|---|---|---|---|---|---|---|---|---|
| D0001 | 2026-12-16 | project | 平台根 = project 下的 platform 子目录，project 只是容器 | 部署边界清晰，workspace 与交付物分离 | 根直接放 workspace 根 | `AGENTS.md` §1 | superseded | 001 | 由 D0024 取代 |
| D0002 | 2026-12-16 | project | 前端 = Vue3 + Vite | 组件生态与任务进度组件契合 | React + Vite | `project/core/shell` | landed | 000 | — |
| D0003 | 2026-12-16 | project | manifest JSON v2；workflow YAML | JSON 便于校验，YAML 便于编排 | 统一 YAML | `AGENTS.d/rules/workspace/project/manifest.md`、`project/tooling/validator/schema` | landed | 000 | — |
| D0004 | 2026-12-16 | project | 开发期校验器 = Python | 轻量、CI 即用、不进运行时 | Go 校验器 | `project/tooling/validator` | landed | 000 | — |
| D0005 | 2026-12-16 | project | SQLite WAL + `modernc.org/sqlite` | 纯 Go、单二进制、离线可用 | 内存存储、CGO 驱动 | `project/core/store` | landed | 000 | — |
| D0006 | 2026-12-16 | project | SSE 默认进度，轮询降级 | 单向推送够用，实现简单 | WebSocket 默认 | `project/core/api` | landed | 000 | — |
| D0007 | 2026-12-16 | project | 固定命名空间 + 无分隔符命名 | 类型由目录表达，名称不承载层级 | 名称内编码分类 | `AGENTS.d/rules/workspace/project/naming.md`、`project/tooling/validator` | landed | 001 | — |
| D0008 | 2026-12-16 | project | 认证默认反向代理鉴权 | 不引入内建账号体系与凭据存储 | 内建 RBAC | `project/core/api` | landed | 010 | 挂 010 执行项 |
| D0009 | 2026-12-16 | project, workspace | 插件导入与部署形态暂缓，无明确需求时不定方案 | 避免先定方案再找需求 | 先定方案再实现 | `AGENTS.d/requirements/archive/009_plugin.md`、`AGENTS.d/requirements/archive/011_deploy.md` | superseded | 009 | 由 D0014 取代；009 已 dropped |
| D0010 | 2026-12-16 | project | manifest `description` 用单句文本成分 | 结构化字段收益低、迁移成本高 | `purpose/scope_in/scope_out` | `project/tooling/validator` | landed | 003 | — |
| D0011 | 2026-12-16 | workspace | 需求卡即 issue：状态在卡、执行项在卡、清单生成 | 去掉第二套编号与快照 | 清单表格 + backlog 文件 | `AGENTS.d/rules/workspace/requirement/card.md`、`project/tooling/check/consistency.py` | landed | 004 | — |
| D0012 | 2026-12-17 | workspace | 文档治理采用 requirement/decision/design 三时间轴；status 不落盘、history 归档、decision 单文件 | 三种产物生命周期不同，合并会漂移 | 保留 status/history/domain/spec 五目录 | `AGENTS.md`、`AGENTS.d/rules/workspace/requirement/decision.md`、`AGENTS.d/rules/workspace/agent/design.md` | landed | 014 | 五目录收敛 |
| D0013 | 2026-12-18 | workspace | batch 即交付分组：B00–B05 为历史批次（闭组），B06 起为会话分组；同时最多一个受约束组 landing | 组内顺序与并发边界必须在立契时可机读，避免多组并行推进 | 先做自动 spawn 编排器、依赖事后从聊天推断 | `AGENTS.d/rules/workspace/requirement/batch.md`、`project/tooling/check/consistency.py` | landed | 021 | legacy 组允许既有 doing 卡收尾 |
| D0014 | 2026-12-18 | project, workspace | 009 插件与 extension 示例暂缓并从当前基线移除；011 离线部署优先落地 | 插件/扩展模型未成熟，先收窄范围；部署是可验证的交付能力 | 继续保留 009/extension 占位并等需求 | `AGENTS.d/requirements/archive/009_plugin.md`、`AGENTS.d/requirements/archive/011_deploy.md`、`AGENTS.d/requirements/013_v4compliance.md` | superseded | 011 | 009 标 dropped；extension 示例已由 022 移除；011 部分由 D0017 取代 |
| D0015 | 2026-12-18 | project, workspace | 当前只推进 011/022；008 复核未过期、保留待排期；007/005/013 暂缓、006 废弃 | 先收交付与清理，未成熟项不预建；008 有 applicability 数据，保留为有效缺口 | 继续并推 runtime/credential/domain | `AGENTS.d/requirements/005_serveracceptance.md`、`AGENTS.d/requirements/archive/006_credential.md`、`AGENTS.d/requirements/007_execution.md`、`AGENTS.d/requirements/008_rulematch.md`、`AGENTS.d/requirements/013_v4compliance.md` | landed | 011 | 011/022 完成后本轮收口；008 是否接续另定 |
| D0016 | 2026-12-19 | workspace | 011 离线部署暂缓：目标机直接 git clone + 构建，不产出/使用离线 tar | Linux 目标机已有 Git/Go/Node，离线包维护成本高于收益 | 继续维护 tar 包与离线安装链路 | `AGENTS.d/requirements/archive/011_deploy.md` | superseded | 011 | 由 D0017 取代；部署目录已删除 |
| D0017 | 2026-12-19 | workspace | 删除 tooling/deploy；部署不属于平台项目本身；011 dropped | 部署脚本是交付环境产物，不应进入源码树；需要时另立交付卡 | 保留 install/systemd 备用 | `AGENTS.d/requirements/archive/011_deploy.md` | landed | 011 | 013 部署项同步移除 |
| D0018 | 2026-12-19 | agent, workspace | 角色 = 执行帽：由 agent 按步骤声明/切换，不要求 human 指派；四角色细则合并到规则树 | 角色是写范围/门禁/交接物的约定，不是会话身份；减少 human 调度 | 保持会话角色门禁、human 指派切换 | `AGENTS.md`、`AGENTS.d/rules/workspace/agent/roles/model.md`、`AGENTS.d/rules/workspace/agent/execution.md` | landed | 023 | review 独立性仍要求独立 pass |
| D0019 | 2026-12-19 | workspace, project, agent | 需求是跨维度变更入口：需求迁到 AGENTS.d/requirements，卡头 targets=agent|project|workspace；决策/方法/真相层后续分阶段迁移 | 需求不是 project 子目录；agent/workspace 变更也是需求；单库保持全局 ID 与 index | 三套需求目录或继续放在 project | `AGENTS.d/requirements/`、`AGENTS.d/rules/workspace/requirement/card.md`、`project/tooling/check/consistency.py` | landed | 024 | Phase 1 只迁需求层 |
| D0020 | 2026-12-19 | agent, project, workspace | 决策是跨维度记录：决策表移到 AGENTS.d/requirements，行带 target；保持单表全局 ID | 全局 ID/引用/单表解析不适合按维度拆表 | 三套决策目录 | `AGENTS.d/requirements/decision.md`、`project/tooling/check/consistency.py`、`project/tooling/check/status.py` | landed | 025 | Phase 2 只迁决策层 |
| D0021 | 2026-12-19 | agent, project, workspace | requirement/decision/design/change/diagnosis/workflow 是跨维度方法，独立到 AGENTS.d/methods/ | 方法被所有维度使用，放 agent/process 会误导归属 | 继续留在 agent/process 或分散到各维度 | `AGENTS.d/rules/workspace/agent/` | superseded | 026 | 由 D0023 取代；methods 已下沉 |
| D0022 | 2026-12-19 | agent, workspace | roles/execution 归 agent 真相层；layout/document/git 归 workspace 真相层；删除 agent/process | 按管理者和消费者分：AI 自身规则 vs 工作区治理 | 继续混在 agent/process | `AGENTS.d/rules/workspace/agent/`、`AGENTS.d/rules/workspace/` | landed | 027 | Phase 4 只迁真相层 |
| D0023 | 2026-12-19 | agent, project, workspace | 三维统一 `rules/`；methods/archive 下沉到维度；layout 并入 AGENTS.md §2.3；删除 raw | 顶层 methods/archive/raw 是混合层；layout 与路由重复 | 继续保留顶层 methods/archive/raw/layout | `AGENTS.md`、`AGENTS.d/rules/workspace/agent/`、`AGENTS.d/rules/workspace/git/` | landed | 028 | Phase 5 完成三维统一 |
| D0024 | 2026-12-19 | project, workspace | 去掉 platform 子目录：`project/` 即项目根，`AGENTS.d/project/` 即项目维度根 | 多一层 platform 没有语义，只增加路径与工具根 | 保留 platform 子目录作为容器 | `project/`、`AGENTS.d/rules/workspace/project/` | landed | 029 | D0001 被取代 |
| D0025 | 2026-12-19 | agent, project, workspace | 四类分工：rules=约束/红线，methods=怎么做，design=当前方案真相，spec=稳定契约；方法按维度下沉 | rules 混入方法导致与 design/spec 边界不清 | 继续把方法放 rules 或顶层 methods | `AGENTS.md`、`AGENTS.d/rules/workspace/agent/`、`AGENTS.d/rules/workspace/document.md` | superseded | 030 | 由 D0026 取代：project 不再有 methods |
| D0026 | 2026-12-19 | agent, project, workspace | project 只留 spec/design/archive；design/change/diagnosis/workflow 方法归 agent/methods，project/methods 删除 | spec 对应 project 开发目录；design 文档是 project 方案，但 design 方法是 agent 工作流 | 继续在 project/methods 放方法 | `AGENTS.md`、`AGENTS.d/rules/workspace/agent/`、`AGENTS.d/rules/workspace/project/` | landed | 031 | D0025 的 project/methods 部分被取代 |
| D0027 | 2026-12-19 | agent, project, workspace | 暂缓用卡头 `hold: DNNNN` 表达；index/status/preflight 跳过挂起卡 | 正文「暂缓说明」不可机读，index 会把暂缓卡列为可执行 | 新增 `onhold` 状态；只靠正文说明 | `AGENTS.d/rules/workspace/requirement/status.md`、`project/tooling/check/consistency.py`、`project/tooling/check/status.py` | landed | 033 | 挂起集合仍由 D0015 决定 |
