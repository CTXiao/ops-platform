<!--
status: active
owner: lead
updated: 2026-12-17
confirmed_by: human
-->
# 骨架生成

> 工具使用指南，不定义平台契约；契约见同目录 `manifest.md`、`naming.md`、`workflow.md`。

来源：`project/tooling/scaffold/scaffold.py`；模板在同目录 `template/`。

以下示例在 `project/` 内执行；在仓库根执行时给脚本路径加 `project/` 前缀。

## 用法

```bash
# 新模块：自动建实体 manifest + 维度目录/占位载荷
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
python tooling/scaffold/scaffold.py doc design postgres_acceptance --title PostgreSQL 接维 --owner dev

# 新需求（只生成卡头与标题；正文按 AGENTS.d/requirements/method.md 规则写）
python tooling/scaffold/scaffold.py req backup --title 备份规范 --batch B06 \
  --source "human 2026-12-17：备份缺失"

# 新发布说明
python tooling/scaffold/scaffold.py release v010 --version 0.1.0
```

## 生成内容

| 命令 | 产物 |
|---|---|
| `module` | 实体 `00_manifest.json`；每个维度的占位载荷；`status: draft` |
| `dimension` | 维度占位载荷；回写父 manifest 的 `dimensions.path/entry` |
| `workflow` | `00_manifest.json` + `workflow.yaml`；YAML `id` 直接等于实体 ID |
| `doc` | 带头部的 Markdown；`doc <kind> <path>`，kind 取 `agent|spec|design` |
| `req` | `requirements/<NNN>_<topic>.md`；随后运行 `python project/tooling/check/consistency.py --write` 重生成清单（等价 `make -C project index`） |
| `release` | `AGENTS.d/project/release_<topic>.md` |

## 约束

- 目标已存在直接失败；不覆盖。
- 名称必须是单 token `[a-z][a-z0-9]*`；context 必须属于固定集合。
- 文档与 manifest 默认 `draft`；需求卡默认 `proposed`；占位 `TODO` 必须替换后才能转 `active`。
- 生成后必须跑 `project/tooling/check/check.ps1`（Linux：`check.sh`）；失败按 `AGENTS.d/agent/methods/diagnosis.md` 处理。
- 模板是唯一骨架来源；禁止手写重复骨架或在别处复制模板。
- 模板变更属于规则变更：同次更新本文件与 `validation.md`。

## 模板清单

| 文件 | 用途 |
|---|---|
| `module.manifest.json` | module/core 实体 |
| `workflow.manifest.json` | flow 实体 |
| `workflow.yaml` | flow DAG |
| `doc.md` | AGENTS.d 文档 |
| `requirement.md` | 需求卡 |
| `release.md` | 发布说明 |
