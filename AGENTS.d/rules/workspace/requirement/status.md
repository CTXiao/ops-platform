<!--
status: active
owner: lead
scope: workspace/requirement
enforced_by: consistency
updated: 2026-12-20
-->
# 需求状态

| 状态 | 含义 | 进入条件 |
|---|---|---|
| `proposed` | 待确认 | 起草完成；不得携带执行项 |
| `accepted` | 已确认待实施 | human 确认；有可执行验收 |
| `doing` | 实施中 | 至少一个未完成执行项 |
| `done` | 完成 | 全部执行项勾选且验收通过 |
| `dropped` | 废弃 | human 决定不做；不携带执行项 |

- 状态由 lead 更新；dev 只勾自己卡内的执行项。
- `accepted`/`doing` 才能启动 `/ops-build`；`proposed` 不启动。
- `done` 后只读并归档，见 `archive.md`；`dropped` 同次归档。
- 暂缓用卡头 `hold: DNNNN`，不改状态；挂起卡不启动、不计入“下一张可执行”。
- 恢复时清 `hold`，重写 scope 与执行项。
- `consistency.py` 校验：`proposed`/`dropped` 不得有执行项；`done` 不得有未勾选项；`doing` 至少要有一项未完成。
