<!--
status: active
owner: lead
scope: workspace
enforced_by: review
updated: 2026-12-20
-->
# 全局理念

以下理念对所有 scope 生效；与具体规则冲突时停下裁决，不用理念覆盖规则。

## 独立性

- 模块、需求、发布必须能独立验收；一个模块的验收不依赖另一个模块的内部状态。
- review 独立于 dev：同一改动不能同一 pass 自批；高风险改动必须独立会话或 agent。
- 依赖必须显式声明在 manifest、需求卡或 workflow capability 中；不靠隐式顺序、共享可变状态或“先跑那个”。
- 一个路径同一时间只有一个写 owner；跨帽任务顺序执行。

检查：`validate.py` 校验 manifest `parent`/`dimensions`；review 按 `agent/roles/review/duties.md` 检查越权与隐式依赖。

## 解耦合

- 模块只通过 manifest、feature 契约、标准字段、workflow capability 交互；不读他模块内部文件、表或私有函数。
- 跨模块数据只走 `asset` 标准字段与 `type_path`；不建模块私有关联表。
- 改动一个模块不应要求改另一个模块的代码；必须同改时先改契约，再改两侧。
- 不新增同义模型、兼容层或第二套生命周期来绕开耦合。

检查：`validate.py` 校验 workflow capability 可解析；review 检查跨模块引用是否走契约。

## 高内聚

- 一个模块对应一个被管理对象；动作与结果放 feature，不为动作拆模块。
- 同一 feature 的维度放同一实体目录；相关逻辑不跨目录分散。
- 不为“复用”把不相关逻辑塞进 `core/`；core 只放通用能力。
- 一个文件/模块只承担一个 subject；边界写进 manifest `description`。

检查：`validate.py` 校验 active module 有 feature 或子模块；review 检查职责混杂与 core 污染。

## 异步

- 长任务默认异步：提交返回 `task_id`，按 Task/Node/Step 推进，不阻塞请求。
- 同步接口只用于短读与配置；耗时操作必须可查询进度、可取消、可重试。
- 异步任务必须有状态、心跳、超时与失败原因；禁止静默执行。
- 进度以 SSE 为主、轮询降级；前端展示总进度与失败原因，不只给百分比。

检查：`rules/workspace/project/core/runtime/task.md` 定义状态与事件字段；review 检查耗时接口是否阻塞。

## 唯一性

- 同一概念只有一个 owner、一个模型、一个生命周期、一个存储/审计边界。
- 同一信息只写一处；第二来源（同义表、目录、字段、文档、规则）直接拒绝。
- 全局 ID 唯一且可机械推导；引用用全 ID，禁止裸名。
- 新增表、目录、字段前先证明不能复用；新增必须说明为什么不能复用。
- 规则只有一个权威源；入口摘要不复制正文。

检查：`consistency.py` 校验需求号、批次依赖、规则 scope、`design` 引用唯一；`validate.py` 校验 manifest/feature ID 全局唯一。

## 新增理念

- 新理念必须是可判定的约束，并给出检查命令或 review 检查项；无检查项不写入。
- 理念只在 `rules/workspace/principles.md` 写一次；子 scope 只加严。
