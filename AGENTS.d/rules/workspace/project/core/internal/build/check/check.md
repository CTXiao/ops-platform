<!--
status: active
owner: lead
scope: workspace/project/core/internal/build/check
enforced_by: review
updated: 2026-12-23
-->
# check

- gate 固定顺序：go test、go vet、tree scan、consistency、frontend；任一失败即返回非 0。
- tree scan 必须对真实模块树执行 `build`，版本取自 `platform.json`；临时清单检查后删除。
- consistency 失败不得合并；不得用跳过参数绕过。
- 新增检查只能追加步骤，不得删减既有步骤。
- 规则镜像不要求运行期目录（data、bin、dist、node_modules）拥有 scope。
