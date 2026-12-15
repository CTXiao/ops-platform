<!--
status: active
owner: dev
updated: 2026-12-15
-->
# Validator

V4 树的启动/CI 校验器。运行时不依赖 Python；仅开发/CI 使用。

```bash
python -m pip install -r requirements.txt
python validate.py --root ../..
python -m unittest discover -s . -p "test_*.py"
```

退出码：0 通过；1 有错误。`--json` 输出机器可读摘要。

- `schema/`：manifest/workflow/task 的 JSON Schema。
- `template/`：新建节点/能力/workflow 的模板。
- `example/`：任务示例。
