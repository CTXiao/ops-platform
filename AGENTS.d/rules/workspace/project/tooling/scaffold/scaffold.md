<!--
status: active
owner: lead
scope: workspace/project/tooling/scaffold
enforced_by: check
updated: 2026-12-21
-->
# 骨架生成

- 骨架生成必须使用 `project/tooling/scaffold/scaffold.py`；模板必须在 `project/tooling/scaffold/template/`；以下命令必须在仓库根执行。

## 用法

```bash
# 新模块：自动建实体 manifest + 维度目录/占位载荷
python project/tooling/scaffold/scaffold.py module server postgres --title PostgreSQL --features inventory,check --dimensions backend,db,commands,checks

# 新 core 实体
python project/tooling/scaffold/scaffold.py module core runtime --core --title 运行时 --features execute

# 给已有实体加维度
python project/tooling/scaffold/scaffold.py dimension module/server/bmc queries

# 新 flow 实体
python project/tooling/scaffold/scaffold.py workflow k8s certrotate --title 证书轮换

# 新规则文件（自动写 scope 头）
python project/tooling/scaffold/scaffold.py doc project module/server/bmc/backend --title BMC 采集

# 新需求（卡头 + R1 骨架；正文按 requirement/card.md 写）
python project/tooling/scaffold/scaffold.py req backup --title 备份规范 --batch B06 --hats dev --source "human 2026-12-20：备份缺失"

# 新发布说明
python project/tooling/scaffold/scaffold.py release v010 --version 0.1.0
```

## 生成内容

| 命令 | 产物 |
|---|---|
| `module` | 实体 `00_manifest.json`；每个维度的占位载荷；`status: draft` |
| `dimension` | 维度占位载荷；回写父 manifest 的 `dimensions.path/entry` |
| `workflow` | `00_manifest.json` + `workflow.yaml`；YAML `id` 等于实体 ID |
| `doc` | 带 `status/owner/scope/updated` 头的规则文件；scope 取 `rules/workspace/` 下的目录 |
| `req` | `requirements/<NNN>_<topic>.md`；默认 `batch=B06`，R1 时间戳含时分；补齐全量内容后运行 `python project/tooling/check/consistency.py --write` |
| `release` | `AGENTS.d/requirements/release_<topic>.md` |

## 约束

- 目标已存在直接失败；不覆盖。
- 名称必须是单 token `[a-z][a-z0-9]*`；context 必须属于固定集合。
- 文档与 manifest 默认 `draft`；需求卡不设 `proposed`，建卡即 `accepted`；需求卡骨架中的占位 `TODO` 必须替换并通过 `consistency.py` 后才算有效卡。
- 生成后必须人工检查；失败按 `../../../agent/diagnosis.md` 处理。
- 模板是唯一骨架来源；禁止手写重复骨架或在别处复制模板。
- 模板变更属于规则变更：同次更新本文件。
