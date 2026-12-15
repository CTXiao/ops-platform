<!--
status: active
owner: lead
updated: 2026-12-15
source: docs/doc_dev/platform/v4_landing_plan.md
-->
# 校验器与 CI

## 运行

```bash
python project/platform/validator/validate.py --root project
python -m unittest discover -s project/platform/validator -p "test_*.py"
```

## 检查内容

- `project/` 根与节点 manifest 存在、路径/ID/父节点一致。
- 目录层级符合 `allowed_child_kinds`。
- 能力 ID 全局唯一；引用文件存在。
- 强相关能力必须有 `applicability` 维度；模式合法。
- workflow 清单与文件一致；DAG 无环；能力引用存在；高危步骤有人工确认。
- 输出 JSON 摘要，供 CI 采集。

## CI 建议

1. 先跑校验器，失败即拒绝合并。
2. 再跑 `cd project/platform/backend && go test ./... && go build -o ../../bin/ops-platform ./cmd/ops-platform`（需要 Go 1.22+），以及 `cd project/platform/frontend-shell && npm run build`。
3. 发布时只复制 `project/` 内容到 `/opt/ops-platform/`。
