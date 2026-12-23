<!--
status: active
owner: lead
updated: 2026-12-24
confirmed_by: human
-->
# AGENTS.md

本文件是 workspace 唯一入口：先读本文件，再按 §3 读取判定加载规则；不按任务名查表。

## 1. 优先级与硬边界

- 优先级：human 明确指令 > 本文件 > `AGENTS.d/rules/**`（binding） > 局部说明；规则冲突停下裁决。
- `AGENTS.d/requirements/**` 是非绑定输入与变更依据，不参与优先级；manifest 是事实，必须满足规则。
- 冲突、缺信息、目标路径未登记：停止写入，报告 lead。
- 工作区根 = 本文件所在目录；唯一 Git 根 = 工作区根；禁止子仓库与嵌套 `.git`。
- 根目录只允许 `AGENTS.md`、`.gitignore`、`.git/`、`AGENTS.d/`、`project/`、`outputs/`。
- 本文件是 workspace 唯一入口；禁止 README、workspace 索引与第二入口；`project/docs/` 与模块 `docs/` 是工程手册，不属于 workspace 入口；密钥与真实凭据禁止入库。

## 2. 帽子与写前声明

- 帽子只有 `lead`、`dev`、`review`、`release`；每步只戴一顶，写前声明 `hat: <name>`；未声明或未知帽只读（fail-closed）。
- 任务→帽、写范围、独立性：`AGENTS.d/rules/workspace/agent/roles/`。

## 3. 读取判定

基线：`AGENTS.d/rules/workspace/*.md` + `AGENTS.d/rules/workspace/rule/*.md` + `AGENTS.d/rules/workspace/agent/*.md`。

- 目标：任务改 `project/` 哪个路径，就读 `AGENTS.d/rules/workspace/project/<path>` 的祖先链；涉及父子模块时另读 `AGENTS.d/rules/workspace/project/modules/inheritance.md`。
- 现网：读 `AGENTS.d/rules/workspace/production/`；只读观察与部署目录内受控部署。
- 角色：当前 hat 读 `AGENTS.d/rules/workspace/agent/<role>/`。
- 动作：commit/push 读 `AGENTS.d/rules/workspace/git/`；archive 读 `AGENTS.d/rules/workspace/document.md`。
- 需求卡：用卡头 `scope`/`owner`/`hats`/`actions` + 实际命令判定。
- 目标、hat、动作任一缺失：停。

## 4. 流程

接单 → 立契 → 实现 → 验证 → 评审 → 提交 → 交付。

- 阶段、门禁、停止条件：`AGENTS.d/rules/workspace/agent/execution.md`。
- 立契：`AGENTS.d/rules/workspace/requirement/`；无验收不 `accepted`。
- 验证：人工按规则执行并留证据；失败按 `AGENTS.d/rules/workspace/agent/diagnosis.md`。

## 5. 最小读写

- 开始只读最小集：本文件 → §3 判定链 → 目标规则；禁止全仓扫描。
- 写前读当前帽细则与目标 scope 规则链；只改必要文件。
- 证据 = 命令 + 结果摘要 + diff；禁止“应该可以”。
- `requirements/index.md` 是生成物，禁止手改；`consistency.py --write` 重生成。
- 归档不删除；改路径同次全局替换并搜索验证。
