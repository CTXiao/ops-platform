<!--
status: active
owner: lead
updated: 2026-12-16
confirmed_by: human
-->
# 工作待办（需求派生）

唯一执行队列。每条必须来自 `../requirement/index.md` 的需求；无需求的执行项不得存在。

- 两区：`Agent structure`（lead 写）、`Development`（dev 写自己名下条目，lead 可改全部）。
- 状态只取 `open | doing | blocked`；完成后删除条目，需求状态由 `requirement/index.md` 维护。
- `Development` 条目进入 `open/doing` 前必须写全 `../../agent/process/requirement.md` 的字段。
- 决策未定的 `blocked` 条目只写决策、建议默认、触发条件；决策完成后先补全字段再转 `open`。
- 2026-12-16 复核：原 7 条全部仍有效，非历史残留；已逐条绑定需求。

## 1. Agent structure

### A001 文档链接与旧路径自动检查

- 需求：012
- 问题：路径迁移后旧引用只能人工搜索，容易漂移。
- 变更：`tooling/check` 增加检查——禁止旧 `docs/` 路径、失效相对链接、指向不存在文件的引用。
- 影响面：`tooling/check`、`tooling/validator`、`AGENTS.md` §4.2。
- 验收：故意写入一个旧路径引用能被拦下；`make check` 通过。
- owner：lead
- 状态：open

### A002 manifest 描述结构化

- 需求：003
- 问题：`description` 仍可能退化为标题复述，缺少边界字段。
- 变更：评估用 `purpose/scope_in/scope_out` 替换或补充 `description`。
- 影响面：`spec/manifest.md`、schema、70 个 `00_manifest.json`。
- 验收：validator 可拒绝复述型描述；存量 manifest 完成迁移。
- owner：lead
- 状态：blocked（决策：字段方案；建议默认：purpose + scope_in + scope_out；触发：下一轮 manifest 规范修订）

## 2. Development

### D001 执行引擎（任务 + workflow DAG）

- 需求：007
- 对象：task 与其关联的 workflow 定义。
- 动作：按 DAG 推进 node/step、传参、并发、重试、失败处理、写入进度事件。
- 生命周期：任务创建 → 运行 → 结束；不新增独立生命周期。
- 边界：`core/runtime` 执行；不实现采集与操作能力，不实现规则匹配。
- 变化轴：步骤类型、执行模式、并发与重试策略。

- 分类：feature（`core/runtime` 新增 feature）。
- 现有复用：`core/runtime` 的 `Task/Node/Step`、状态八态、SSE 事件；`core/store` 持久化。
- 单一来源：`core/runtime`；不新建 workflow 执行器目录。
- 第二来源检查：不新增 `workflow_task` 表；执行状态复用 `task/task_node/task_step`。
- 反例测试：同步步骤、异步步骤、失败重试三种共用同一模型；workflow 与无 workflow 任务共用同一推进器。
- manifest diff：`core/runtime` 增加 feature `execute`，dimensions 复用现有。
- 验收：单测覆盖顺序执行、失败、重试、并发上限；`make check` 通过；任务 API 冒烟通过。
- owner：dev
- 状态：open

### D002 规则匹配器与无适配报错

- 需求：008
- 对象：feature × 资源实例。
- 动作：按 `applicability` 匹配可执行 feature；无匹配时返回明确错误码。
- 生命周期：无独立生命周期（纯计算）。
- 边界：`core/registry` 提供匹配；不执行、不入库业务结果。
- 变化轴：匹配维度扩展（vendor/os/version/service/cluster）。

- 分类：feature（`core/registry` 新增 feature）。
- 现有复用：manifest 的 `applicability`、`entity`；validator 现有维度定义。
- 单一来源：`core/registry`。
- 第二来源检查：不新增 `rule_match` 表；命中记录写任务 artifact。
- 反例测试：强相关无匹配必须报错；弱相关空维度必须通过。
- manifest diff：`core/registry` 增加 feature `match`。
- 验收：错误码 + 单测覆盖强/弱相关；`make check` 通过。
- owner：dev
- 状态：open

### D003 插件目录导入与注册

- 需求：009
- 对象：extension 包。
- 动作：导入目录、校验 manifest 与 feature、注册；失败回滚。
- 生命周期：导入 → 启用 → 停用 → 移除。
- 边界：`core/plugin`；不实现采集能力，不改内置模块。
- 变化轴：包格式（目录/zip）、签名策略。

- 分类：entity（新增 `core/plugin`）。
- 现有复用：manifest v2 模型、validator、extension 示例实体。
- 单一来源：`core/plugin`。
- 第二来源检查：不复制 feature 模型；插件实体仍走 `00_manifest.json`。
- 反例测试：内置模块与插件同一模型都能被加载并出现在注册表。
- manifest diff：新增 `core/plugin` 实体与 feature `import`。
- 验收：导入成功、校验失败拒绝、回滚三组用例；`make check` 通过。
- owner：dev
- 状态：blocked（决策：包格式与签名；建议默认：目录导入 + 校验，zip 与签名后置；触发：第一个外挂包）

### D004 认证方式

- 需求：010
- 对象：HTTP 访问入口。
- 动作：确定认证与鉴权模型。
- 边界：`core/api` 与部署层；不改变业务 feature。

- 分类：type（在既有访问控制概念下选择实现方式）。
- 现有复用：无既有认证实现。
- 单一来源：未定；确定后必须只有一处实现。
- 第二来源检查：禁止模块各自实现登录。
- 反例测试：代理鉴权与内置鉴权不得并存两套权限模型。
- 验收：未登录请求被拒绝；权限不足返回明确错误；审计可查。
- owner：human
- 状态：blocked（决策：认证方式；建议默认：反向代理鉴权优先；触发：多人或远程访问）

### D005 离线部署脚本

- 需求：011
- 对象：单目录部署产物。
- 动作：生成目录结构、注册 systemd、启停与升级。
- 边界：`tooling` 与 `conf`；不改业务代码。

- 分类：feature（在 `tooling` 下新增部署脚本实体）。
- 现有复用：`Makefile`、`conf/config.example.yaml`、`bin/`。
- 单一来源：`tooling`；不复制部署逻辑到文档。
- 第二来源检查：不新增第二套路径约定；沿用 `project/platform/` 结构。
- 反例测试：全新机器一次安装可启动；升级不丢 `data/` 与 `conf/`。
- 验收：目标机执行安装后 `/healthz` 通过；服务重启自启。
- owner：dev
- 状态：blocked（决策：部署形态；建议默认：systemd + 单目录脚本；触发：首次发布）
