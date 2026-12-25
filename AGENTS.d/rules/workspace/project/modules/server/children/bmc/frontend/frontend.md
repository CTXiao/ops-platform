<!--
status: active
owner: lead
scope: workspace/project/modules/server/children/bmc/frontend
enforced_by: review
updated: 2026-12-22
-->
# frontend

- 认证失败、IPMI 超时、无适配卡片必须显式提示，不得静默留空。
- 关联必须带审计证据；无证据的关联不得展示为已确认。
- 卡片必须展示厂商、型号、序列号、电源、传感器、固件；缺失字段标明未采集。
