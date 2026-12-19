<!--
status: active
owner: lead
updated: 2026-12-19
confirmed_by: human
-->
# 工作区与放置

适用范围：创建、移动、删除文件，或判断目标路径。

## 根目录

只允许：`AGENTS.md`、`.gitignore`、`.git/`、`.agents/`、`AGENTS.d/`、`project/`、`outputs/`。

- `.agents/skills/ops-*`：项目本地命令；只被当前工作区发现。
- `AGENTS.d/`：知识、流程、规则、项目事实。
- `project/`：代码、manifest、构建。
- `outputs/`：过程产物，不入库。
- 根目录不放散文件；不建 README、第二入口、子仓库。

## AGENTS.d

```text
AGENTS.d/
├── requirements/              # 跨维度需求卡 + 生成清单
├── decisions/                 # 跨维度决策表
├── methods/                   # 需求/决策/设计/变更/诊断/工作流方法
├── agent/                     # AI 自身
│   ├── roles.md
│   └── execution.md
├── workspace/                 # 工作区治理
│   ├── layout.md
│   ├── document.md
│   └── git.md
├── project/platform/          # 本项目：做过什么、为什么
│   ├── design/                # 跨需求设计（当前真相）
│   ├── spec/                  # 平台规范/契约
│   └── release_<topic>.md
├── archive/                   # 以前是什么；status: archived
└── raw/                       # L3 证据；忽略，不入库
```

- `agent/` 放 AI 自身；`workspace/` 放工作区治理；`requirements/`/`decisions/`/`methods/` 放跨维度变更层；`project/` 放平台事实。
- `archive/` 只读；`raw/` 不默认读、不作为规则来源。
- 方法见 `AGENTS.d/methods/`；AI 自身见 `agent/`；工作区治理见 `workspace/`。

## project/platform

```text
project/platform/
├── 00_manifest.json
├── core/        runtime api store registry ai shell config plugin
├── module/      server network os service cluster cloud
├── flow/        server k8s cloud
├── extension/
├── tooling/     validator check scaffold
├── conf/ data/ bin/
```

- 命名空间目录不是实体，不放 manifest、不放实现。
- 只有实体、工作流、扩展、支撑节点有 `00_manifest.json`；维度由父 manifest 声明。
- 平台根就是树根；`tree` 是抽象，不建目录。

## 放置规则

- 方法：`AGENTS.d/methods/`；AI 自身：`AGENTS.d/agent/`；工作区：`AGENTS.d/workspace/`。
- 平台规范/契约：`AGENTS.d/project/platform/spec/`。
- 需求：`AGENTS.d/requirements/`；决策：`AGENTS.d/decisions/`；设计、发布：`AGENTS.d/project/platform/`。
- 代码、manifest、测试：`project/platform/<namespace>/`。
- 项目本地命令：`.agents/skills/ops-*/SKILL.md`。
- 过程产物：`outputs/output_agent/<hat>/`、`outputs/output_project/`。
- 历史：`AGENTS.d/archive/`；L3 证据：`AGENTS.d/raw/`。

- 新路径先登记本文件与 `AGENTS.d/agent/roles.md` 的写范围，再创建。
- 命名规则见 `AGENTS.d/project/platform/spec/naming.md`；manifest 规则见 `manifest.md`。
