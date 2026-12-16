<!--
status: active
owner: lead
updated: 2026-12-16
confirmed_by: human
-->
# 骨架生成

来源：`project/platform/tooling/scaffold/scaffold.py`；模板在同目录 `template/`。

## 用法

```bash
# 新模块：自动建实体 manifest + 维度目录/清单 + 占位载荷
python tooling/scaffold/scaffold.py module server postgres --title PostgreSQL \
  --features inventory,check --dimensions backend,db,commands,checks

# 新 core 实体
python tooling/scaffold/scaffold.py module core runtime --core --title 运行时 --features execute

# 给已有实体加维度
python tooling/scaffold/scaffold.py dimension module/server/bmc queries

# 新 flow 实体（manifest + workflow.yaml，id 与 manifest 一致）
python tooling/scaffold/scaffold.py workflow k8s certrotate --title 证书轮换

# 新文档（自动写文件头）
python tooling/scaffold/scaffold.py doc spec backup --title 备份规范
python tooling/scaffold/scaffold.py doc domain postgres_acceptance --title PostgreSQL 接维 --owner dev

# 新需求（写卡并追加到需求清单）
python tooling/scaffold/scaffold.py req backup --title 备份规范 --batch B06 \
  --accept "备份可恢复；演练记录可查" --accept-text "可恢复"

# 新发布说明
python tooling/scaffold/scaffold.py release v010 --version 0.1.0
```

## 生成内容

| 命令 | 产物 |
|---|---|
| `module` | 实体 `00_manifest.json`；每个维度的 `00_manifest.json` 与占位载荷；`status: draft` |
| `dimension` | 维度 `00_manifest.json` + 占位载荷；回写父 manifest 的 `dimensions` |
| `workflow` | `00_manifest.json` + `workflow.yaml`；YAML `id` 直接等于实体 ID |
| `doc` | 带头部的 Markdown；`doc <kind> <path>`，kind 取 `agent|process|spec|status|decision|domain|history|archive` |
| `req` | `requirement/<NNN>_<topic>.md` + 追加 `requirement/index.md` 一行 |
| `release` | `history/release_<topic>.md` |

## 约束

- 目标已存在直接失败；不覆盖。
- 名称必须是单 token `[a-z][a-z0-9]*`；context 必须属于固定集合。
- 生成物一律 `draft`；占位 `TODO` 必须替换后才能转 `active`。
- 生成后必须跑 `make check`；失败按 `process/diagnosis.md` 处理。
- 模板是唯一骨架来源；禁止手写重复骨架或在别处复制模板。
- 模板变更属于规则变更：同次更新本文件与 `validation.md`。

## 模板清单

| 文件 | 用途 |
|---|---|
| `module.manifest.json` | module/core 实体 |
| `dimension.manifest.json` | 维度节点 |
| `workflow.manifest.json` | flow 实体 |
| `workflow.yaml` | flow DAG |
| `doc.md` | AGENTS.d 文档 |
| `requirement.md` | 需求卡 |
| `release.md` | 发布说明 |
