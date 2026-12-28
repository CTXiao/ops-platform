# 平台手册索引

- 平台版本：`platform.json`。
- 启动清单：`dist/start.json`（`build` 子命令生成）。
- 模块目录：`modules/<context>/children/<name>/`，按 `module.json` 声明。
- 编排目录：`orchestrations/<context>/children/<name>/`，`type: orchestration`。
- 外部包：`packages/<name>/`，与内置同模型，按 `module.json` 声明。
- 能力契约：`core/api/capabilities`；对象存储契约：`core/api/storage`。
- 执行与进度：`core/api/task.md`、`core/internal/runtime/task.md`、`core/frontend/task.md`。
- AI：只在 Web 客户端侧，默认关闭；服务端不部署模型、不访问外部大模型。
- 启动与部署：`run.md`。
- 迁移与批次：`AGENTS.d/requirements/archive/049_v5framework.md`。
- 交接包：`handover.md`。
- 项目配置导出导入：`transfer.md`。