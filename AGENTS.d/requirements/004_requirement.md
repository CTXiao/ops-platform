<!--
status: done
owner: lead
batch: B02
labels: process
priority: p0
targets: workspace
updated: 2026-12-17
source: human 2026-12-16：缺需求目录与清单；backlog 被动、疑似残留；讨论结论应转需求；改为卡即 issue
decisions: D0011
-->

# 需求体系与执行项

## 目标

需求为唯一 issue；执行项写在卡内；清单由脚本生成，不再维护第二套编号。

## 范围

- 包含：`requirement/` 目录、卡格式、执行项、生成清单与校验。
- 不含：优先级排期算法。

## 验收

- 卡内含 front matter 与执行项；清单为生成物且与卡一致。
- 不存在独立 backlog 文件与 A/D 编号。

## 关联

- 文档：`requirements/index.md`、`AGENTS.d/methods/requirement.md`
