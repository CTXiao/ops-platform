<!--
status: active
owner: lead
scope: workspace/requirement
enforced_by: consistency
updated: 2026-12-21
confirmed_by: human
-->
# 需求状态

| 状态 | 含义 | 进入条件 |
|---|---|---|
| `accepted` | 已确认待实施 | 建卡即进入；必填键齐全、验收可执行、至少一条执行项 |
| `doing` | 实施中 | 至少一条执行项 `status=doing` |
| `done` | 完成 | 执行项全部勾选且 `status=done` |
| `dropped` | 废弃 | human 决定不做；不携带执行项 |

- 不设 `proposed`；未确认的需求不建卡，见 `card.md`。
- 状态由 lead 更新；dev 只改自己卡内的执行项。
- `accepted`/`doing` 才能启动执行。
- `done` 后只读并归档，见 `archive.md`；`dropped` 同次归档。
- 暂缓用卡头 `hold: <原因>`，不改状态；挂起卡不启动、不计入“下一张可执行”。
- 恢复时清 `hold`，重写 scope 与执行项。
- `consistency.py` 校验：`accepted`/`doing` 至少一条执行项；`doing` 至少一条 `status=doing`；`done` 不得有 `status!=done` 的执行项；`dropped` 不得有执行项。
