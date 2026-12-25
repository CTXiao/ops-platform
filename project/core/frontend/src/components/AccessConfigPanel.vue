<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import type { AccessCredential, CredentialTypeDecl, Execution } from "../types";
import { persistAccessCredential, persistAccessRanges, reloadCommandCenter, removeAccessCredential, startProjectOnboarding, state } from "../lib/store";
import UiButton from "../ui/UiButton.vue";
import OnboardingRunStatus from "./OnboardingRunStatus.vue";

const props = defineProps<{ projectId: string; section: "credentials" | "ranges" | "run" }>();
const emit = defineEmits<{ (event: "run", execution: Execution): void }>();

interface CredentialDraft {
  id: string;
  name: string;
  type_id: string;
  fields: Record<string, string>;
  range_ids: string[];
  existing: boolean;
  origin: "manual" | "discovered";
  editable: boolean;
  sourceLabel: string;
}

const busy = ref(false);
const error = ref("");
const notice = ref("");
const rangeDrafts = reactive<Record<string, string>>({});
const credentialDrafts = reactive<CredentialDraft[]>([]);
const draftGeneration = ref(0);
const activeRunId = ref("");
const confirmExclusive = ref(false);

const rangeTypes = computed(() => state.accessConfig?.range_types ?? []);
const ranges = computed(() => state.accessConfig?.ranges ?? []);
const newestOnboardingRun = computed(() => state.commandExecutions.find((item) => item.type === "onboarding"));
const requiresConfirmation = computed(() => (state.onboardingPlan?.tasks ?? []).some((task) => task.requires_confirmation));
const collectorSummary = computed(() => {
  const counts = new Map<string, { title: string; count: number }>();
  for (const task of state.onboardingPlan?.tasks ?? []) {
    const current = counts.get(task.collector_id) ?? { title: task.collector_title, count: 0 };
    current.count += 1;
    counts.set(task.collector_id, current);
  }
  return Array.from(counts.values());
});
const rangeGroups = computed(() => rangeTypes.value.map((item) => ({
  ...item,
  ranges: ranges.value.filter((range) => range.category === item.id)
})));

function credentialType(id: string): CredentialTypeDecl | undefined {
  return state.accessConfig?.credential_types.find((item) => item.id === id);
}
function categoryTitle(id: string): string {
  return rangeTypes.value.find((item) => item.id === id)?.title ?? id;
}
function rangeLabel(id: string): string {
  const range = ranges.value.find((item) => item.id === id);
  return range ? categoryTitle(range.category) + " · " + range.cidr : id;
}
function boundSummary(ids: string[]): string {
  return ids.length ? ids.map(rangeLabel).join("、") : "未绑定范围";
}
function sourceLabel(modulePath: string[], version: string): string {
  return modulePath.join(" → ") + (version ? " · " + version : "");
}
function draftFromCredential(item: AccessCredential): CredentialDraft {
  const fields: Record<string, string> = {};
  for (const field of credentialType(item.type_id)?.fields ?? []) {
    fields[field.name] = field.secret ? "" : (item.public_fields[field.name] ?? "");
  }
  const declaration = credentialType(item.type_id);
  const source = item.origin === "discovered"
    ? sourceLabel(item.source.module_path, item.source.version)
    : sourceLabel(declaration?.module_path ?? [], declaration?.version ?? "") + " 声明";
  return { id: item.id, name: item.name, type_id: item.type_id, fields, range_ids: [...item.range_ids], existing: true, origin: item.origin, editable: item.origin === "manual", sourceLabel: source };
}
function rebuildDrafts(): void {
  const config = state.accessConfig;
  if (!config) return;
  draftGeneration.value += 1;
  for (const key of Object.keys(rangeDrafts)) delete rangeDrafts[key];
  for (const item of config.range_types) {
    rangeDrafts[item.id] = config.ranges.filter((range) => range.category === item.id).map((range) => range.cidr).join("\n");
  }
  credentialDrafts.splice(0, credentialDrafts.length, ...config.credentials.map(draftFromCredential));
}
watch(() => state.accessConfig, rebuildDrafts, { immediate: true });
watch(() => props.projectId, () => { activeRunId.value = ""; error.value = ""; notice.value = ""; });
watch(requiresConfirmation, (value) => { if (!value) confirmExclusive.value = false; });

function addDraft(): void {
  const type = state.accessConfig?.credential_types[0];
  if (!type) { error.value = "当前没有已启用的凭据类型声明"; return; }
  const fields: Record<string, string> = {};
  for (const field of type.fields) fields[field.name] = "";
  credentialDrafts.push({ id: "", name: "", type_id: type.id, fields, range_ids: [], existing: false, origin: "manual", editable: true, sourceLabel: "保存后由后端登记模块来源" });
}
function changeType(row: CredentialDraft): void {
  const fields: Record<string, string> = {};
  for (const field of credentialType(row.type_id)?.fields ?? []) fields[field.name] = "";
  row.fields = fields;
  row.range_ids = [];
}
function buildCredentialInput(row: CredentialDraft) {
  if (!row.name.trim()) throw new Error("凭据名称必填");
  const declaration = credentialType(row.type_id);
  if (!declaration) throw new Error("未知凭据类型");
  const fields: Record<string, string> = {};
  for (const field of declaration.fields) {
    const value = row.fields[field.name] ?? "";
    if (field.secret) {
      if (!value.trim() && !row.existing) { if (field.required) throw new Error(declaration.title + "：" + field.label + "必填"); continue; }
      if (value.trim()) fields[field.name] = value;
    } else {
      if (field.required && !value.trim()) throw new Error(declaration.title + "：" + field.label + "必填");
      fields[field.name] = value;
    }
  }
  return { name: row.name.trim(), type_id: row.type_id, fields, range_ids: [...row.range_ids] };
}

async function saveAllCredentials(): Promise<void> {
  error.value = ""; notice.value = ""; busy.value = true;
  let saved = 0;
  try {
    for (const row of credentialDrafts) {
      if (!row.editable) continue;
      if (row.existing && !row.name.trim()) throw new Error("已有凭据名称不能为空");
      const input = buildCredentialInput(row);
      await persistAccessCredential(props.projectId, row.existing ? row.id : "", input);
      saved += 1;
    }
    notice.value = "已保存 " + saved + " 条目标侧凭据，账密字段已加密入库；自动发现凭据保持只读";
  } catch (reason) { error.value = String(reason); }
  finally { busy.value = false; await reloadCommandCenter(); rebuildDrafts(); }
}

async function removeCredential(row: CredentialDraft): Promise<void> {
  error.value = ""; notice.value = "";
  if (!row.existing) { const index = credentialDrafts.indexOf(row); if (index >= 0) credentialDrafts.splice(index, 1); return; }
  busy.value = true;
  try {
    await removeAccessCredential(props.projectId, row.id);
    notice.value = "已删除凭据：" + row.name;
    await reloadCommandCenter(); rebuildDrafts();
  } catch (reason) { error.value = String(reason); } finally { busy.value = false; }
}

async function saveRanges(): Promise<void> {
  error.value = ""; notice.value = ""; busy.value = true;
  try {
    await persistAccessRanges(props.projectId, rangeTypes.value.map((item) => ({ category: item.id, input: rangeDrafts[item.id] ?? "" })));
    notice.value = "网段已保存并规范化";
    await reloadCommandCenter(); rebuildDrafts();
  } catch (reason) { error.value = String(reason); } finally { busy.value = false; }
}

async function startRun(incremental: boolean): Promise<void> {
  error.value = ""; notice.value = ""; busy.value = true;
  try {
    const previous = incremental && newestOnboardingRun.value ? newestOnboardingRun.value.id : "";
    const root = await startProjectOnboarding(props.projectId, previous, confirmExclusive.value);
    activeRunId.value = root.id;
    emit("run", root);
    notice.value = "已提交一次接入运行，独立步骤与目标正在并发执行";
    await reloadCommandCenter();
  } catch (reason) { error.value = String(reason); } finally { busy.value = false; }
}
async function onRunChanged(): Promise<void> { await reloadCommandCenter(); rebuildDrafts(); }
</script>

<template>
<section id="landing-config" class="command-card access-workbench">
  <header class="command-card-head section-head">
    <div><p class="eyebrow">接入配置</p><h2>目标侧凭据、四类网段与一次性接入</h2></div>
    <span class="muted">凭据 {{ state.accessConfig?.credentials.length ?? 0 }} · 范围 {{ ranges.length }} · 自动采集器 {{ state.accessConfig?.collectors.filter((item) => item.automatic).length ?? 0 }}</span>
  </header>
  <p class="ui-hint">这里的目标侧账密只用于采集现网资产，不是登录本平台的账号。账密字段加密落库，页面与执行记录只显示元数据；凭据必须显式绑定已录入范围。</p>
  <p v-if="error" class="error" role="alert">{{ error }}</p>
  <p v-if="notice" class="access-notice">{{ notice }}</p>

  <div v-if="section === 'credentials'" class="access-block">
    <header class="access-block-head"><div><p class="eyebrow">01 · 凭据库</p><h3>多行编辑同一类型或多类型账密</h3></div><UiButton size="sm" :disabled="busy" @click="addDraft">添加凭据行</UiButton></header>
    <p v-if="credentialDrafts.length === 0" class="ui-hint">尚无凭据。点击“添加凭据行”输入一条或多条。</p>
    <div class="credential-grid">
      <article v-for="(row, index) in credentialDrafts" :key="draftGeneration + '-' + (row.id || 'new-' + index)" class="credential-editor">
        <header>
          <label class="field-label">凭据名称<input v-model="row.name" :disabled="!row.editable" :aria-label="'凭据名称-' + index" placeholder="例如 prod-os-a" /></label>
          <label class="field-label">类型<select v-model="row.type_id" :disabled="!row.editable" :aria-label="'凭据类型-' + index" @change="changeType(row)"><option v-for="item in state.accessConfig?.credential_types ?? []" :key="item.id" :value="item.id">{{ item.title }}（{{ item.id }}）</option></select></label>
          <span class="source-badge">{{ row.existing ? row.sourceLabel : "保存后由后端绑定模块来源" }}{{ row.editable ? "" : " · 自动发现只读" }}</span>
          <UiButton size="sm" :disabled="busy" @click="removeCredential(row)">{{ row.existing ? "删除" : "移除" }}</UiButton>
        </header>
        <div class="credential-fields">
          <label v-for="field in credentialType(row.type_id)?.fields ?? []" :key="field.name" class="field-label">
            {{ field.label }}<b v-if="field.required"> *</b>
            <input v-model="row.fields[field.name]" :disabled="!row.editable" :type="field.secret ? 'password' : 'text'" autocomplete="new-password" :placeholder="field.secret ? (row.existing ? '已加密保存，留空保持不变' : '输入' + field.label) : field.label" />
          </label>
        </div>
        <details class="range-bindings" :open="!row.existing || row.range_ids.length === 0">
          <summary><span>显式绑定范围</span><strong>{{ row.range_ids.length }} 项</strong><span class="bound-preview">{{ boundSummary(row.range_ids) }}</span></summary>
          <div class="range-options">
            <p v-if="ranges.length === 0" class="ui-hint">先保存网段，再把凭据绑定到具体范围；同类型范围只能绑定一条专用凭据。</p>
            <label v-for="range in ranges" :key="range.id" class="range-choice"><input v-model="row.range_ids" :disabled="!row.editable" type="checkbox" :value="range.id" /><span>{{ categoryTitle(range.category) }} · {{ range.cidr }}</span></label>
          </div>
        </details>
      </article>
    </div>
    <div class="action-row" v-if="credentialDrafts.length"><UiButton variant="primary" :disabled="busy" @click="saveAllCredentials">{{ busy ? "保存中…" : "保存全部凭据" }}</UiButton></div>
  </div>

  <div v-if="section === 'ranges'" class="access-block">
    <header class="access-block-head"><div><p class="eyebrow">02 · 网段</p><h3>四类范围统一批量粘贴与规范化</h3></div><UiButton variant="primary" size="sm" :disabled="busy" @click="saveRanges">{{ busy ? "保存中…" : "保存网段" }}</UiButton></header>
    <p class="ui-hint">每个输入框可混用中英文逗号、顿号、空格、Tab、换行与 |。无掩码 IPv4 为 /32 单节点，支持 IPv4 CIDR；不支持起止范围和 IPv6。</p>
    <div class="range-grid">
      <label v-for="item in rangeTypes" :key="item.id" class="range-editor"><span>{{ item.title }}<small>{{ rangeDrafts[item.id] ? "已录入" : "待录入" }}</small></span><textarea v-model="rangeDrafts[item.id]" rows="3" placeholder="例如：10.0.0.1, 10.0.0.2/24 | 10.0.1.10" :aria-label="item.title + '网段输入'"></textarea></label>
    </div>
    <div class="normalized-ranges">
      <section v-for="group in rangeGroups" :key="group.id">
        <h4>{{ group.title }} <span>{{ group.ranges.length }}</span></h4>
        <p v-if="group.ranges.length === 0" class="ui-hint">尚无规范化范围</p>
        <div v-else class="range-chips"><span v-for="range in group.ranges" :key="range.id" class="range-chip"><code>{{ range.cidr }}</code><small>{{ range.address_count }} 个地址</small></span></div>
      </section>
    </div>
  </div>

  <div v-if="section === 'run'" class="access-block onboarding-block">
    <header class="access-block-head"><div><p class="eyebrow">03 · 一次性接入</p><h3>计划预览与一次启动</h3></div><span class="muted">{{ state.onboardingPlan?.tasks.length ?? 0 }} 个任务</span></header>
    <p class="ui-hint">模块根据已保存凭据、绑定范围与底层采集器声明自动生成计划；不会再让你逐条选择动作或填写内部采集参数。</p>
    <div v-if="collectorSummary.length" class="collector-summary"><span v-for="item in collectorSummary" :key="item.title" class="meta-chip">{{ item.title }} · {{ item.count }} 个目标</span></div>
    <ul v-if="state.onboardingPlan?.warnings.length" class="plan-warnings"><li v-for="item in state.onboardingPlan.warnings" :key="item">{{ item }}</li></ul>
    <label v-if="requiresConfirmation" class="exclusive-confirm"><input v-model="confirmExclusive" type="checkbox" /> 本次计划包含独占/高危采集器，我已确认按当前范围与凭据执行</label>
    <p v-if="state.accessConfig && state.accessConfig.collectors.filter((item) => item.automatic).length === 0" class="ui-hint">当前启用模块尚未声明可自动执行的采集器。接入配置可以先保存；具体采集适配在现网清单确认后由模块补齐，前端无需改动。</p>
    <div class="action-row">
      <UiButton variant="primary" :disabled="busy || !(state.onboardingPlan?.tasks.length) || (requiresConfirmation && !confirmExclusive)" @click="startRun(true)">{{ busy ? "提交中…" : !(state.onboardingPlan?.tasks.length) ? "暂无自动采集任务" : newestOnboardingRun ? "开始接入（跳过已完成）" : "开始接入" }}</UiButton>
      <UiButton v-if="newestOnboardingRun" :disabled="busy || !(state.onboardingPlan?.tasks.length) || (requiresConfirmation && !confirmExclusive)" @click="startRun(false)">全部重新接入</UiButton>
    </div>
    <OnboardingRunStatus v-if="activeRunId || newestOnboardingRun" :key="activeRunId || newestOnboardingRun?.id" :run-id="activeRunId || newestOnboardingRun?.id || ''" :project-id="projectId" :requires-confirmation="requiresConfirmation" @finished="onRunChanged" @started="activeRunId = $event.id" />
  </div>
</section>
</template>

<style scoped>
.access-workbench { display: grid; gap: 14px; }
.access-notice { padding: 8px 12px; border-left: 3px solid #2f855a; background: #f0fff4; color: #22543d; border-radius: 6px; }
.access-block { border-top: 1px solid var(--line, #dfe5ec); padding-top: 12px; display: grid; gap: 10px; }
.access-block-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 14px; }
.access-block-head h3 { margin: 2px 0 0; font-size: 17px; }
.credential-grid { display: grid; gap: 12px; }
.credential-editor { border: 1px solid var(--line, #dfe5ec); border-radius: 10px; padding: 12px; display: grid; gap: 10px; background: #fbfdff; }
.credential-editor > header { display: grid; grid-template-columns: minmax(160px, 1.2fr) minmax(180px, 1.2fr) minmax(160px, 1fr) auto; align-items: end; gap: 10px; }
.field-label { display: grid; gap: 4px; font-size: 12px; color: #526171; }
.field-label b { color: #c53030; }
.credential-fields { display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 10px; }
.credential-editor input, .credential-editor select, .range-editor textarea { width: 100%; box-sizing: border-box; border: 1px solid #cbd5e0; border-radius: 6px; padding: 7px 9px; background: #fff; font: inherit; }
.source-badge { align-self: center; font-size: 11px; color: #4a5568; background: #edf2f7; border-radius: 999px; padding: 4px 8px; line-height: 1.35; }
.range-bindings { border: 1px dashed #cbd5e0; border-radius: 8px; padding: 0; margin: 0; }
.range-bindings summary { display: flex; align-items: center; gap: 7px; padding: 7px 10px; cursor: pointer; font-size: 12px; color: #526171; list-style: none; }
.range-bindings summary::-webkit-details-marker { display: none; }
.range-bindings summary::before { content: "▸"; color: #718096; }
.range-bindings[open] summary::before { content: "▾"; }
.range-bindings summary strong { color: #2d3748; }
.bound-preview { margin-left: auto; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: #4a5568; }
.range-options { border-top: 1px dashed #cbd5e0; padding: 8px 10px; display: flex; flex-wrap: wrap; gap: 6px 14px; }
.range-choice { display: inline-flex; align-items: center; gap: 5px; font-size: 12px; color: #2d3748; }
.range-choice input { width: auto; }
.range-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
.range-editor { display: grid; gap: 5px; font-size: 13px; font-weight: 600; }
.range-editor span { display: flex; justify-content: space-between; }
.range-editor small { font-weight: 400; color: #718096; }
.normalized-ranges { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
.normalized-ranges h4 { margin: 0 0 5px; font-size: 13px; }
.normalized-ranges h4 span { color: #718096; font-weight: 400; }
.range-chips { display: flex; flex-wrap: wrap; gap: 6px; }
.range-chip { display: inline-flex; align-items: center; gap: 6px; border: 1px solid #cbd5e0; border-radius: 6px; padding: 3px 7px; background: #fff; }
.range-chip small { color: #718096; font-size: 11px; }
.collector-summary { display: flex; flex-wrap: wrap; gap: 6px; }
.plan-warnings { margin: 0; padding-left: 18px; color: #975a16; font-size: 13px; }
.exclusive-confirm { display: flex; align-items: center; gap: 7px; font-size: 13px; color: #9c4221; background: #fffaf0; border: 1px solid #fbd38d; border-radius: 7px; padding: 8px 10px; }
@media (max-width: 960px) { .credential-editor > header { grid-template-columns: 1fr 1fr; } .range-grid, .normalized-ranges { grid-template-columns: 1fr; } }
</style>
