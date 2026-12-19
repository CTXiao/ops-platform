<!--
status: active
owner: dev
updated: 2026-12-15
-->
# Validator

平台树校验器。结构用 JSON Schema，语义用 Python；仅开发/CI 使用，不进入运行时。

```bash
python -m pip install -r requirements.txt
python validate.py --root ../..
python -m unittest discover -s . -p "test_*.py"
```

退出码：0 通过；1 有错误。`--json` 输出机器可读摘要。

- `schema/`：manifest / workflow / task 的 JSON Schema，validator 强制执行（未知字段直接失败）。
- `example/`：任务示例。
- 新建实体骨架在 `tooling/scaffold`，不在此目录。
