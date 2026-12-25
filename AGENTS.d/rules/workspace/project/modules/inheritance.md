<!--
status: active
owner: lead
scope: workspace/project/modules
enforced_by: review
updated: 2026-12-23
-->
# 父子继承

## 继承面

- 标识：子 ID 必须是 `<父 ID>.<子名>`，目录在父的 `children/` 下。
- 命名空间：子只能继承父前缀，不得另起顶层命名空间。
- 配置：父提供默认值，子只覆盖白名单键；凭据、权限、destructive、平台依赖不可覆盖。
- 能力契约：契约由 group/service 声明，adapter 只能同名实现；契约 ID 全局唯一。
- 权限与确认：父设定的 `destructive` 与人工确认只能加严，子不得放宽。
- 审计：子记录必须带父对象 ID 与 execution/action 坐标。
- 进度聚合：父进度由子聚合；`failed` 上传为父 `partial`，全部失败才为 `failed`；`blocked` 上传为父 `blocked`。
- 状态机：父子共用同一状态枚举与迁移表。
- 错误码：子使用父命名空间下的 `<namespace>.<reason>`。
- 关联 kind：子使用父域的 `<domain>_<relation>`，不新造域。
- 日志/trace：子继承父 trace，不另起 trace。
- 规则：子 scope 只能加严父规则，不能放宽；不重复父规则正文。
- 生命周期：父禁用或冻结时子默认不可用；子声明独立启用必须显式且依赖满足。
- 文档/测试：父提供公共样例，子提供差异样例与 fixtures。
- 页面片段：父提供容器与挂载点，子只填片段。

## 不继承

- 子模块的 `entries` 与实现文件。
- 子模块的 `compatibility`（厂商/型号/版本）。
- 子模块私有能力实现与命令模板。
- 子模块的 fixtures 与测试。

## 算法

- 配置合并：父默认 → 子覆盖；白名单键为超时、重试、并发、日志级别、临时路径；命中白名单才允许覆盖。
- 进度聚合：子等权平均得到父进度；父状态取子最严重状态，`partial` 不上传为失败。
- 权限继承：父确认策略是下限；父禁用时子不可启用。

## 前端片段继承

- 父模块拥有槽位组合、基础 `ui.yaml` 与回退；子模块只提供差异片段。
- 子模块可声明 `frontend/ui.yaml` 与受控 Vue；`extends` 只能指向直接父模块。
- 合并顺序为 root → child → grandchild，构建期解析；运行期不合并。
- 子可 add_fields/add_sections/add_actions 或覆盖白名单键；不得删除父必填项，不得放宽 confirm、destructive、安全约束。
- 子片段不得新增顶层路由、壳、全局样式或独立 store；组件路径必须在本模块内。
- 子禁用时父片段回退；父禁用时子不可用；未启用模块片段不进入构建。
- 片段 ID 全局唯一；同一 section/action ID 冲突即构建失败。
