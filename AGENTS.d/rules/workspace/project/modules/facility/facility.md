<!--
status: active
owner: lead
scope: workspace/project/modules/facility
enforced_by: review
updated: 2026-12-23
-->
# facility

- 只声明位置类型与关系，不提供采集能力。
- 位置链单向：position→rack→room→datacenter→province。
- server 的归属边只在本模块声明一次，禁止在 bmc 重复声明。
- 身份键按层级编码，禁止用名称代替。

