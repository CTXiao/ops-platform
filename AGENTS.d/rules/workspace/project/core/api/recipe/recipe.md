<!--
status: active
owner: lead
scope: workspace/project/core/api/recipe
enforced_by: review
updated: 2026-12-23
-->
# recipe

- 信封只有 `recipe/v1`；`spec/id/version/inputs/steps/emit` 严格校验，未知键必须拒绝。
- `extension` 是唯一自由区，引擎不读取、不校验、原样保留。
- 引擎不得出现厂商名、命令字符串、字段名或业务判断；这些只能来自 YAML。
- `run` 是 shell 命令，输入只经 `OPS_INPUT_*` 环境变量注入，禁止字符串拼接。
- 步骤只能线性执行，禁止分支、循环、跳转与引用其他配方；编排属于 workflow。
- 配方不得反向依赖模块代码；模块只负责定位目录并注册处理器。
- 未声明 `entries.commands` 的模块不得加载配方；声明后每个文件必须对应本模块能力。
- 加载发生在启动时，读模块目录，不 embed；改配方不需重编二进制。
- 每一步的原始输出必须经 ArtifactSink 落盘并登记 artifact；落盘失败即步骤失败，不允许无证据继续。
- 解析器固定为 kv、env、text、table、json；table 除 rows/count 外必须暴露首行字段，供 emit 模板直接引用。
