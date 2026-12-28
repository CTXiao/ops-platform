<script setup lang="ts">
import { computed, nextTick, reactive, ref, watch } from "vue";
import type { AccessCredential, CredentialTypeDecl } from "../types";
import { persistAccessCredential, persistAccessRanges, reloadCommandCenter, removeAccessCredential, startProjectOnboarding, state } from "../lib/store";
import UiButton from "../ui/UiButton.vue";
import OnboardingRunStatus from "./OnboardingRunStatus.vue";

const props = defineProps<{ projectId: string }>();

interface CredentialDraft {
  draftKey: string;
  id: string;
  type_id: string;
  fields: Record<string, string>;
  range_ids: string[];
  existing: boolean;
  origin: "manual" | "discovered";
  editable: boolean;
}

let draftSequence = 0;
const busy = ref(false);
const error = ref("");
const notice = ref("");
const rangeDrafts = reactive<Record<string, string>>({});
const credentialDrafts = reactive<CredentialDraft[]>([]);
const activeRunId = ref("");
const confirmExclusive = ref(false);
const rangePickerKey = ref("");

const rangeTypes = computed(() => state.accessConfig?.range_types ?? []);
const ranges = computed(() => state.accessConfig?.ranges ?? []);
const newestOnboardingRun = computed(() => state.commandExecutions.find((item) => item.type === "onboarding"));
const requiresConfirmation = computed(() => (state.onboardingPlan?.tasks ?? []).some((task) => task.requires_confirmation));
const rangePickerRow = computed<CredentialDraft | null>(() => credentialDrafts.find((row) => row.draftKey === rangePickerKey.value) ?? null);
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
function draftFromCredential(item: AccessCredential): CredentialDraft {
  const fields: Record<string, string> = {};
  for (const field of credentialType(item.type_id)?.fields ?? []) {
    fields[field.name] = field.secret ? "" : (item.public_fields[field.name] ?? "");
  }
  return {
    draftKey: item.id,
    id: item.id,
    type_id: item.type_id,
    fields,
    range_ids: [...item.range_ids],
    existing: true,
    origin: item.origin,
    editable: item.origin === "manual"
  };
}
function rebuildDrafts(): void {
  const config = state.accessConfig;
  if (!config) return;
  for (const key of Object.keys(rangeDrafts)) delete rangeDrafts[key];
  for (const item of config.range_types) {
    rangeDrafts[item.id] = config.ranges.filter((range) => range.category === item.id).map((range) => range.cidr).join("\n");
  }
  credentialDrafts.splice(0, credentialDrafts.length, ...config.credentials.map(draftFromCredential));
  if (rangePickerKey.value && !credentialDrafts.some((row) => row.draftKey === rangePickerKey.value)) rangePickerKey.value = "";
}
watch(() => state.accessConfig, rebuildDrafts, { immediate: true });
watch(() => props.projectId, () => { activeRunId.value = ""; error.value = ""; notice.value = ""; rangePickerKey.value = ""; });
watch(requiresConfirmation, (value) => { if (!value) confirmExclusive.value = false; });

function addDraft(): void {
  const type = state.accessConfig?.credential_types[0];
  if (!type) { error.value = "当前没有已启用的凭据类型声明"; return; }
  const fields: Record<string, string> = {};
  for (const field of type.fields) fields[field.name] = "";
  draftSequence += 1;
  const draftKey = "new-" + draftSequence;
  credentialDrafts.push({ draftKey, id: "", type_id: type.id, fields, range_ids: [], existing: false, origin: "manual", editable: true });
  void nextTick(() => document.querySelector<HTMLElement>('[data-row-key="' + draftKey + '"] .row-type')?.focus());
}
function changeType(row: CredentialDraft): void {
  const fields: Record<string, string> = {};
  for (const field of credentialType(row.type_id)?.fields ?? []) fields[field.name] = "";
  row.fields = fields;
  row.range_ids = [];
}
function buildCredentialInput(row: CredentialDraft) {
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
  return { type_id: row.type_id, fields, range_ids: [...row.range_ids] };
}
function openRangePicker(row: CredentialDraft): void {
  if (!row.editable) return;
  rangePickerKey.value = row.draftKey;
  void nextTick(() => document.getElementById("range-picker-close")?.focus());
}
function closeRangePicker(): void {
  const key = rangePickerKey.value;
  rangePickerKey.value = "";
  if (key) void nextTick(() => document.querySelector<HTMLElement>('[data-range-key="' + key + '"]')?.focus());
}
function removeDraft(row: CredentialDraft): void {
  if (!row.editable) return;
  if (!row.existing) {
    const index = credentialDrafts.indexOf(row);
    if (index >= 0) credentialDrafts.splice(index, 1);
    return;
  }
  void deleteCredential(row);
}
async function saveAllCredentials(): Promise<void> {
  error.value = ""; notice.value = ""; busy.value = true;
  let saved = 0;
  try {
    for (const row of credentialDrafts) {
      if (!row.editable) continue;
      const input = buildCredentialInput(row);
      await persistAccessCredential(props.projectId, row.existing ? row.id : "", input);
      saved += 1;
    }
    notice.value = "已保存 " + saved + " 条目标侧凭据";
  } catch (reason) { error.value = String(reason); }
  finally { busy.value = false; await reloadCommandCenter(); rebuildDrafts(); }
}
async function deleteCredential(row: CredentialDraft): Promise<void> {
  if (!row.editable) return;
  error.value = ""; notice.value = "";
  busy.value = true;
  try {
    await removeAccessCredential(props.projectId, row.id);
    notice.value = "已删除凭据";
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
    notice.value = "已提交接入运行";
    await reloadCommandCenter();
  } catch (reason) { error.value = String(reason); } finally { busy.value = false; }
}
async function onRunChanged(): Promise<void> { await reloadCommandCenter(); rebuildDrafts(); }
</script>

<template>
<section id="landing-config" class="access-workbench" aria-label="接入工作台">
  <p v-if="error" class="error access-banner" role="alert">{{ error }}</p>
  <p v-if="notice" class="access-notice access-banner">{{ notice }}</p>

  <div class="workbench-grid">
    <section id="workbench-credentials" class="workbench-column credentials-column" tabindex="-1" aria-labelledby="workbench-credentials-title">
      <header class="workbench-column-head">
        <div><p class="eyebrow">01 · 凭据</p><h3 id="workbench-credentials-title">目标侧凭据 <span>{{ credentialDrafts.length }}</span></h3></div>
        <div class="column-actions">
          <UiButton size="sm" :disabled="busy || !(state.accessConfig?.credential_types.length)" @click="addDraft">添加凭据</UiButton>
          <UiButton variant="primary" size="sm" :disabled="busy || !credentialDrafts.some((row) => row.editable)" @click="saveAllCredentials">{{ busy ? "保存中…" : "保存全部凭据" }}</UiButton>
        </div>
      </header>
      <p class="ui-hint column-hint">账密仅用于目标采集并加密落库；自动发现凭据只读。</p>
      <p v-if="credentialDrafts.length === 0" class="ui-hint column-empty">尚无凭据</p>
      <div v-else class="credential-list" aria-label="凭据列表">
        <div v-for="row in credentialDrafts" :key="row.draftKey" class="credential-row" :class="{ readonly: !row.editable }" :data-row-key="row.draftKey">
          <select v-model="row.type_id" class="row-control row-type" :disabled="!row.editable" aria-label="凭据类型" @change="changeType(row)">
            <option v-for="item in state.accessConfig?.credential_types ?? []" :key="item.id" :value="item.id">{{ item.title }}</option>
            <option v-if="!credentialType(row.type_id)" :value="row.type_id">{{ row.type_id }}</option>
          </select>
          <template v-for="field in credentialType(row.type_id)?.fields ?? []" :key="field.name">
            <input
              v-model="row.fields[field.name]"
              class="row-control row-field"
              :type="field.secret ? 'password' : 'text'"
              :disabled="!row.editable"
              autocomplete="new-password"
              :aria-label="field.label"
              :title="field.label"
              :placeholder="field.secret ? (row.existing ? '留空' : field.label) : field.label"
            />
          </template>
          <button
            type="button"
            class="row-range"
            :disabled="!row.editable"
            :data-range-key="row.draftKey"
            aria-haspopup="dialog"
            :aria-expanded="rangePickerKey === row.draftKey"
            :title="boundSummary(row.range_ids)"
            @click="openRangePicker(row)"
          >{{ row.range_ids.length ? "范围 " + row.range_ids.length : "未绑定" }}</button>
          <span v-if="!row.editable" class="row-readonly">只读</span>
          <button v-if="row.editable" type="button" class="row-remove" :aria-label="row.existing ? '删除凭据' : '移除草稿'" :title="row.existing ? '删除凭据' : '移除草稿'" :disabled="busy" @click="removeDraft(row)">×</button>
        </div>
      </div>
    </section>

    <section id="workbench-ranges" class="workbench-column ranges-column" tabindex="-1" aria-labelledby="workbench-ranges-title">
      <header class="workbench-column-head">
        <div><p class="eyebrow">02 · 网段</p><h3 id="workbench-ranges-title">四类地址范围 <span>{{ ranges.length }}</span></h3></div>
        <UiButton variant="primary" size="sm" :disabled="busy" @click="saveRanges">{{ busy ? "保存中…" : "保存网段" }}</UiButton>
      </header>
      <p class="ui-hint column-hint">支持 IPv4/CIDR；无掩码按 /32；分隔符：中英文逗号、顿号、空格、Tab、换行、|；不含范围与 IPv6。</p>
      <div class="range-grid">
        <label v-for="item in rangeTypes" :key="item.id" class="range-editor"><span>{{ item.title }}<small>{{ rangeDrafts[item.id] ? "已录入" : "待录入" }}</small></span><textarea v-model="rangeDrafts[item.id]" rows="3" placeholder="10.0.0.1, 10.0.0.2/24 | 10.0.1.10" :aria-label="item.title + '网段输入'"></textarea></label>
      </div>
      <div class="normalized-ranges">
        <section v-for="group in rangeGroups" :key="group.id">
          <h4>{{ group.title }} <span>{{ group.ranges.length }}</span></h4>
          <p v-if="group.ranges.length === 0" class="ui-hint">尚无规范化范围</p>
          <div v-else class="range-chips"><span v-for="range in group.ranges" :key="range.id" class="range-chip"><code>{{ range.cidr }}</code><small>{{ range.address_count }} 个地址</small></span></div>
        </section>
      </div>
    </section>

    <section id="workbench-run" class="workbench-column run-column onboarding-block" tabindex="-1" aria-labelledby="workbench-run-title">
      <header class="workbench-column-head">
        <div><p class="eyebrow">03 · 接入运行</p><h3 id="workbench-run-title">一次性接入 <span>{{ state.onboardingPlan?.tasks.length ?? 0 }}</span></h3></div>
        <span class="muted column-count">{{ state.accessConfig?.collectors.filter((item) => item.automatic).length ?? 0 }} 个自动采集器</span>
      </header>
      <div v-if="collectorSummary.length" class="collector-summary"><span v-for="item in collectorSummary" :key="item.title" class="meta-chip">{{ item.title }} · {{ item.count }} 个目标</span></div>
      <ul v-if="state.onboardingPlan?.warnings.length" class="plan-warnings"><li v-for="item in state.onboardingPlan.warnings" :key="item">{{ item }}</li></ul>
      <label v-if="requiresConfirmation" class="exclusive-confirm"><input v-model="confirmExclusive" type="checkbox" /> 本次计划包含独占/高危采集器，我已确认按当前范围与凭据执行</label>
      <p v-if="state.accessConfig && state.accessConfig.collectors.filter((item) => item.automatic).length === 0" class="ui-hint">当前模块无可自动执行的采集器。</p>
      <div class="action-row">
        <UiButton variant="primary" :disabled="busy || !(state.onboardingPlan?.tasks.length) || (requiresConfirmation && !confirmExclusive)" @click="startRun(true)">{{ busy ? "提交中…" : !(state.onboardingPlan?.tasks.length) ? "暂无自动采集任务" : newestOnboardingRun ? "开始接入（跳过已完成）" : "开始接入" }}</UiButton>
        <UiButton v-if="newestOnboardingRun" :disabled="busy || !(state.onboardingPlan?.tasks.length) || (requiresConfirmation && !confirmExclusive)" @click="startRun(false)">全部重新接入</UiButton>
      </div>
      <OnboardingRunStatus v-if="activeRunId || newestOnboardingRun" :key="activeRunId || newestOnboardingRun?.id" :run-id="activeRunId || newestOnboardingRun?.id || ''" :project-id="projectId" :requires-confirmation="requiresConfirmation" @finished="onRunChanged" @started="activeRunId = $event.id" />
    </section>
  </div>

  <Teleport to="body">
    <div v-if="rangePickerRow" class="range-picker-backdrop" @click.self="closeRangePicker" @keydown.esc.stop.prevent="closeRangePicker">
      <section class="range-picker" role="dialog" aria-modal="true" aria-labelledby="range-picker-title">
        <header class="range-picker-head">
          <strong id="range-picker-title">选择绑定范围</strong>
          <button id="range-picker-close" type="button" class="range-picker-close" aria-label="关闭" @click="closeRangePicker">×</button>
        </header>
        <div class="range-picker-body">
          <p v-if="ranges.length === 0" class="range-picker-empty">尚无网段</p>
          <label v-for="range in ranges" :key="range.id" class="range-choice">
            <input v-model="rangePickerRow.range_ids" type="checkbox" :value="range.id" />
            <span>{{ categoryTitle(range.category) }} · {{ range.cidr }}</span>
          </label>
        </div>
        <footer class="range-picker-actions"><UiButton variant="primary" size="sm" @click="closeRangePicker">完成</UiButton></footer>
      </section>
    </div>
  </Teleport>
</section>
</template>

<style scoped>
.access-workbench { min-height: 0; min-width: 0; height: 100%; display: flex; flex-direction: column; gap: var(--space-2); overflow: hidden; }
.access-banner { flex: 0 0 auto; margin: 0; padding: var(--space-1) var(--space-2); font-size: var(--text-sm); }
.access-notice { border-left: 3px solid var(--cyan-solid); background: var(--cyan); color: var(--cyan-ink); border-radius: var(--radius-sm); }
.workbench-grid { flex: 1 1 auto; min-height: 0; min-width: 0; display: grid; grid-template-columns: minmax(0, 1.08fr) minmax(0, 1fr) minmax(0, .92fr); gap: var(--panel-gap); align-items: stretch; }
.workbench-column { min-width: 0; min-height: 0; height: 100%; overflow: auto; overscroll-behavior: contain; border: 1px solid var(--line); border-radius: var(--radius); background: var(--surface); padding: var(--space-3); display: flex; flex-direction: column; gap: var(--space-2); }
.workbench-column:focus { outline: none; }
.workbench-column:focus-visible { outline: 2px solid var(--cyan-solid); outline-offset: 1px; }
.workbench-column-head { display: flex; align-items: flex-start; justify-content: space-between; gap: var(--space-2); flex: 0 0 auto; flex-wrap: wrap; }
.workbench-column-head h3 { margin: var(--space-0-5) 0 0; font-size: var(--text-lg); line-height: var(--leading-tight); }
.workbench-column-head h3 span { margin-left: var(--space-1); color: var(--muted); font-size: var(--text-sm); font-weight: var(--weight-regular); }
.column-actions { display: flex; align-items: center; justify-content: flex-end; gap: var(--space-1); flex-wrap: wrap; }
.column-count { font-size: var(--text-xs); white-space: nowrap; padding-top: var(--space-0-5); }
.column-hint { margin: 0; font-size: var(--text-sm); line-height: var(--leading-normal); }
.column-empty { margin: 0; padding: var(--space-3); border: 1px dashed var(--line); border-radius: var(--radius-sm); background: var(--canvas); }
.credential-list { display: grid; gap: var(--space-1); flex: 0 0 auto; min-width: 0; }
.credential-row { display: flex; align-items: center; gap: var(--space-1); flex-wrap: nowrap; min-width: 0; overflow-x: auto; overflow-y: hidden; border: 1px solid var(--line); border-radius: var(--radius-sm); background: var(--canvas); color: var(--ink); padding: var(--space-0-5) var(--space-1); min-height: var(--control-height); }
.credential-row:focus-within { border-color: var(--cyan-border); background: var(--cyan); }
.credential-row.readonly { border-style: dashed; }
.row-control { flex: 0 0 auto; min-height: var(--control-height-sm); height: var(--control-height-sm); border: 1px solid var(--line); border-radius: var(--radius-sm); background: var(--surface); color: var(--ink); padding: 0 var(--space-1-5); font-size: var(--text-sm); line-height: var(--leading-tight); }
.row-type { width: 90px; }
.row-field { width: 66px; }
.row-field::placeholder { color: var(--muted); }
.row-range { flex: 0 0 auto; height: var(--control-height-sm); border: 1px solid var(--line); border-radius: var(--radius-sm); background: var(--surface); color: var(--ink-soft); padding: 0 var(--space-1); font-size: var(--text-xs); cursor: pointer; white-space: nowrap; }
.row-range:hover:not(:disabled) { border-color: var(--ink-soft); color: var(--ink); }
.row-range:disabled { cursor: not-allowed; }
.row-readonly { flex: 0 0 auto; color: var(--muted); font-size: var(--text-xs); white-space: nowrap; }
.row-remove { flex: 0 0 auto; width: var(--control-height-sm); height: var(--control-height-sm); border: 1px solid var(--line); border-radius: var(--radius-sm); background: var(--surface); color: var(--ink-soft); cursor: pointer; font-size: var(--text-md); line-height: 1; padding: 0; }
.row-remove:hover:not(:disabled) { border-color: var(--red-border); color: var(--red-ink); }
.row-remove:disabled { cursor: not-allowed; opacity: .45; }
.range-picker-backdrop { position: fixed; inset: 0; z-index: 60; background: var(--overlay-scrim); display: flex; align-items: center; justify-content: center; padding: var(--space-4); }
.range-picker { width: min(440px, 100%); max-height: 72vh; display: flex; flex-direction: column; gap: var(--space-2); border: 1px solid var(--line); border-radius: var(--radius); background: var(--surface); color: var(--ink); padding: var(--space-3); box-shadow: var(--shadow-card); }
.range-picker-head { display: flex; align-items: center; justify-content: space-between; gap: var(--space-2); }
.range-picker-close { width: var(--control-height-sm); height: var(--control-height-sm); border: 1px solid var(--line); border-radius: var(--radius-sm); background: var(--surface); color: var(--ink-soft); cursor: pointer; font-size: var(--text-md); line-height: 1; padding: 0; }
.range-picker-close:hover { border-color: var(--ink-soft); color: var(--ink); }
.range-picker-body { display: flex; flex-direction: column; gap: var(--space-1-5); overflow: auto; min-height: 0; flex: 1 1 auto; }
.range-picker-empty { margin: 0; color: var(--muted); font-size: var(--text-sm); }
.range-picker-actions { display: flex; justify-content: flex-end; }
.range-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--space-2); flex: 0 0 auto; }
.range-editor { display: grid; gap: var(--space-1); font-size: var(--text-sm); font-weight: var(--weight-semibold); min-width: 0; }
.range-editor span { display: flex; justify-content: space-between; gap: var(--space-1); }
.range-editor small { font-weight: var(--weight-regular); color: var(--muted); font-size: var(--text-2xs); }
.range-editor textarea { margin-top: 0; min-height: 0; padding: var(--space-1-5) var(--space-2); resize: vertical; font-size: var(--text-sm); }
.normalized-ranges { display: grid; gap: var(--space-2); flex: 0 0 auto; padding-top: var(--space-1); border-top: 1px solid var(--line-soft); }
.normalized-ranges h4 { margin: 0 0 var(--space-1); font-size: var(--text-sm); }
.normalized-ranges h4 span { color: var(--muted); font-weight: var(--weight-regular); }
.range-chips { display: flex; flex-wrap: wrap; gap: var(--space-1); }
.range-chip { display: inline-flex; align-items: center; gap: var(--space-1); border: 1px solid var(--line); border-radius: var(--radius-sm); padding: var(--space-0-5) var(--space-1-5); background: var(--canvas); }
.range-chip small { color: var(--muted); font-size: var(--text-2xs); }
.range-choice { display: inline-flex; align-items: center; gap: var(--space-1-5); font-size: var(--text-sm); color: var(--ink-soft); }
.range-choice input { width: auto; min-height: 0; }
.collector-summary { display: flex; flex-wrap: wrap; gap: var(--space-1); }
.plan-warnings { margin: 0; padding-left: var(--space-4); color: var(--yellow-ink); font-size: var(--text-sm); }
.exclusive-confirm { display: flex; align-items: center; gap: var(--space-2); font-size: var(--text-sm); color: var(--yellow-ink); background: var(--yellow); border: 1px solid var(--yellow-border); border-radius: var(--radius-sm); padding: var(--space-2); }
.run-column :deep(.onboarding-run-status) { min-height: 0; padding: var(--space-2); }
@media (max-width: 900px) {
  .workbench-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); grid-template-rows: minmax(0, 1fr) minmax(0, .8fr); }
  .run-column { grid-column: 1 / -1; }
}
</style>
