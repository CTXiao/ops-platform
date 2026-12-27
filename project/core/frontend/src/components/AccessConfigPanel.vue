<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import type { AccessCredential, CredentialTypeDecl } from "../types";
import { persistAccessCredential, persistAccessRanges, reloadCommandCenter, removeAccessCredential, startProjectOnboarding, state } from "../lib/store";
import UiButton from "../ui/UiButton.vue";
import OnboardingRunStatus from "./OnboardingRunStatus.vue";

const props = defineProps<{ projectId: string }>();

interface CredentialDraft {
  draftKey: string;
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

let draftSequence = 0;
const busy = ref(false);
const error = ref("");
const notice = ref("");
const rangeDrafts = reactive<Record<string, string>>({});
const credentialDrafts = reactive<CredentialDraft[]>([]);
const selectedIndex = ref(0);
const editorGeneration = ref(0);
const activeRunId = ref("");
const confirmExclusive = ref(false);

const rangeTypes = computed(() => state.accessConfig?.range_types ?? []);
const ranges = computed(() => state.accessConfig?.ranges ?? []);
const newestOnboardingRun = computed(() => state.commandExecutions.find((item) => item.type === "onboarding"));
const requiresConfirmation = computed(() => (state.onboardingPlan?.tasks ?? []).some((task) => task.requires_confirmation));
const selectedDraft = computed<CredentialDraft | null>(() => credentialDrafts[selectedIndex.value] ?? null);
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
  return { draftKey: item.id, id: item.id, name: item.name, type_id: item.type_id, fields, range_ids: [...item.range_ids], existing: true, origin: item.origin, editable: item.origin === "manual", sourceLabel: source };
}
function rebuildDrafts(): void {
  const config = state.accessConfig;
  if (!config) return;
  editorGeneration.value += 1;
  for (const key of Object.keys(rangeDrafts)) delete rangeDrafts[key];
  for (const item of config.range_types) {
    rangeDrafts[item.id] = config.ranges.filter((range) => range.category === item.id).map((range) => range.cidr).join("\n");
  }
  const previousKey = selectedDraft.value?.draftKey ?? "";
  credentialDrafts.splice(0, credentialDrafts.length, ...config.credentials.map(draftFromCredential));
  const nextIndex = credentialDrafts.findIndex((item) => item.draftKey === previousKey);
  selectedIndex.value = nextIndex >= 0 ? nextIndex : Math.min(selectedIndex.value, Math.max(0, credentialDrafts.length - 1));
}
watch(() => state.accessConfig, rebuildDrafts, { immediate: true });
watch(() => props.projectId, () => { activeRunId.value = ""; error.value = ""; notice.value = ""; selectedIndex.value = 0; });
watch(requiresConfirmation, (value) => { if (!value) confirmExclusive.value = false; });

function addDraft(): void {
  const type = state.accessConfig?.credential_types[0];
  if (!type) { error.value = "当前没有已启用的凭据类型声明"; return; }
  const fields: Record<string, string> = {};
  for (const field of type.fields) fields[field.name] = "";
  draftSequence += 1;
  credentialDrafts.push({ draftKey: "new-" + draftSequence, id: "", name: "", type_id: type.id, fields, range_ids: [], existing: false, origin: "manual", editable: true, sourceLabel: "保存后由后端登记模块来源" });
  selectedIndex.value = credentialDrafts.length - 1;
}
function selectDraft(index: number): void { selectedIndex.value = index; }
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
function rowMeta(row: CredentialDraft): string {
  const type = credentialType(row.type_id)?.title ?? row.type_id;
  const account = row.fields.username?.trim();
  const binding = row.range_ids.length ? row.range_ids.length + " 个范围" : "未绑定";
  return [type, account ? "账号 " + account : "", binding, row.origin === "discovered" ? "自动发现·只读" : row.existing ? "已保存" : "新草稿"].filter(Boolean).join(" · ");
}
function removeDraft(): void {
  const row = selectedDraft.value;
  if (!row) return;
  if (!row.existing) {
    const index = credentialDrafts.indexOf(row);
    if (index >= 0) credentialDrafts.splice(index, 1);
    selectedIndex.value = Math.min(Math.max(0, index), Math.max(0, credentialDrafts.length - 1));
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
      if (row.existing && !row.name.trim()) throw new Error("已有凭据名称不能为空");
      const input = buildCredentialInput(row);
      await persistAccessCredential(props.projectId, row.existing ? row.id : "", input);
      saved += 1;
    }
    notice.value = "已保存 " + saved + " 条目标侧凭据，账密字段已加密入库；自动发现凭据保持只读";
  } catch (reason) { error.value = String(reason); }
  finally { busy.value = false; await reloadCommandCenter(); rebuildDrafts(); }
}

async function deleteCredential(row: CredentialDraft): Promise<void> {
  if (!row.editable) return;
  error.value = ""; notice.value = "";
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
    notice.value = "已提交一次接入运行，独立步骤与目标正在并发执行";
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
        <UiButton size="sm" :disabled="busy" @click="addDraft">添加凭据</UiButton>
      </header>
      <p class="ui-hint column-hint">账密仅用于采集目标环境，字段加密落库；自动发现凭据只读。</p>
      <p v-if="credentialDrafts.length === 0" class="ui-hint column-empty">尚无凭据。点击“添加凭据”创建一条或多条草稿。</p>
      <div v-else class="credential-list" aria-label="凭据列表">
        <button
          v-for="(row, index) in credentialDrafts"
          :key="row.draftKey"
          type="button"
          class="credential-row"
          :class="{ active: index === selectedIndex, readonly: !row.editable }"
          :aria-pressed="index === selectedIndex"
          @click="selectDraft(index)"
        >
          <strong>{{ row.name || "未命名凭据" }}</strong>
          <small>{{ rowMeta(row) }}</small>
          <span class="row-bind-preview">{{ boundSummary(row.range_ids) }}</span>
        </button>
      </div>
      <div v-if="selectedDraft" class="credential-editor" :data-readonly="!selectedDraft.editable">
        <header class="editor-head">
          <strong>{{ selectedDraft.existing ? (selectedDraft.editable ? "编辑选中凭据" : "自动发现凭据（只读）") : "编辑新草稿" }}</strong>
          <UiButton v-if="selectedDraft.editable" size="sm" :disabled="busy" @click="removeDraft">{{ selectedDraft.existing ? "删除" : "移除草稿" }}</UiButton>
        </header>
        <div class="credential-basic">
          <label class="field-label">凭据名称<input v-model="selectedDraft.name" :disabled="!selectedDraft.editable" placeholder="例如 prod-os-a" /></label>
          <label class="field-label">类型<select v-model="selectedDraft.type_id" :disabled="!selectedDraft.editable" @change="changeType(selectedDraft)"><option v-for="item in state.accessConfig?.credential_types ?? []" :key="item.id" :value="item.id">{{ item.title }}（{{ item.id }}）</option></select></label>
        </div>
        <p class="source-line">{{ selectedDraft.existing ? selectedDraft.sourceLabel : "保存后由后端绑定模块来源" }}</p>
        <div class="credential-fields">
          <label v-for="field in credentialType(selectedDraft.type_id)?.fields ?? []" :key="field.name" class="field-label">
            {{ field.label }}<b v-if="field.required"> *</b>
            <input v-model="selectedDraft.fields[field.name]" :disabled="!selectedDraft.editable" :type="field.secret ? 'password' : 'text'" autocomplete="new-password" :placeholder="field.secret ? (selectedDraft.existing ? '已加密保存，留空保持不变' : '输入' + field.label) : field.label" />
          </label>
        </div>
        <details class="range-bindings" :key="editorGeneration + '-' + selectedDraft.draftKey" :open="!selectedDraft.existing || selectedDraft.range_ids.length === 0">
          <summary><span>显式绑定范围</span><strong>{{ selectedDraft.range_ids.length }} 项</strong><span class="bound-preview">{{ boundSummary(selectedDraft.range_ids) }}</span></summary>
          <div class="range-options">
            <p v-if="ranges.length === 0" class="ui-hint">先保存网段，再绑定到具体范围；同类型范围只能绑定一条专用凭据。</p>
            <label v-for="range in ranges" :key="range.id" class="range-choice"><input v-model="selectedDraft.range_ids" :disabled="!selectedDraft.editable" type="checkbox" :value="range.id" /><span>{{ categoryTitle(range.category) }} · {{ range.cidr }}</span></label>
          </div>
        </details>
        <div class="action-row"><UiButton variant="primary" :disabled="busy || !credentialDrafts.some((row) => row.editable)" @click="saveAllCredentials">{{ busy ? "保存中…" : "保存全部凭据" }}</UiButton></div>
      </div>
    </section>

    <section id="workbench-ranges" class="workbench-column ranges-column" tabindex="-1" aria-labelledby="workbench-ranges-title">
      <header class="workbench-column-head">
        <div><p class="eyebrow">02 · 网段</p><h3 id="workbench-ranges-title">四类地址范围 <span>{{ ranges.length }}</span></h3></div>
        <UiButton variant="primary" size="sm" :disabled="busy" @click="saveRanges">{{ busy ? "保存中…" : "保存网段" }}</UiButton>
      </header>
      <p class="ui-hint column-hint">同一输入框可混用中英文逗号、顿号、空格、Tab、换行与 |。无掩码 IPv4 为 /32，支持 IPv4 CIDR；不含起止范围和 IPv6。</p>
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
      <p class="ui-hint column-hint">模块根据已保存凭据、绑定范围与底层采集器声明自动生成计划，一次启动并发执行。</p>
      <div v-if="collectorSummary.length" class="collector-summary"><span v-for="item in collectorSummary" :key="item.title" class="meta-chip">{{ item.title }} · {{ item.count }} 个目标</span></div>
      <ul v-if="state.onboardingPlan?.warnings.length" class="plan-warnings"><li v-for="item in state.onboardingPlan.warnings" :key="item">{{ item }}</li></ul>
      <label v-if="requiresConfirmation" class="exclusive-confirm"><input v-model="confirmExclusive" type="checkbox" /> 本次计划包含独占/高危采集器，我已确认按当前范围与凭据执行</label>
      <p v-if="state.accessConfig && state.accessConfig.collectors.filter((item) => item.automatic).length === 0" class="ui-hint">当前启用模块尚未声明可自动执行的采集器；配置可先保存，具体采集适配由模块补齐。</p>
      <div class="action-row">
        <UiButton variant="primary" :disabled="busy || !(state.onboardingPlan?.tasks.length) || (requiresConfirmation && !confirmExclusive)" @click="startRun(true)">{{ busy ? "提交中…" : !(state.onboardingPlan?.tasks.length) ? "暂无自动采集任务" : newestOnboardingRun ? "开始接入（跳过已完成）" : "开始接入" }}</UiButton>
        <UiButton v-if="newestOnboardingRun" :disabled="busy || !(state.onboardingPlan?.tasks.length) || (requiresConfirmation && !confirmExclusive)" @click="startRun(false)">全部重新接入</UiButton>
      </div>
      <OnboardingRunStatus v-if="activeRunId || newestOnboardingRun" :key="activeRunId || newestOnboardingRun?.id" :run-id="activeRunId || newestOnboardingRun?.id || ''" :project-id="projectId" :requires-confirmation="requiresConfirmation" @finished="onRunChanged" @started="activeRunId = $event.id" />
    </section>
  </div>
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
.workbench-column-head { display: flex; align-items: flex-start; justify-content: space-between; gap: var(--space-2); flex: 0 0 auto; }
.workbench-column-head h3 { margin: var(--space-0-5) 0 0; font-size: var(--text-lg); line-height: var(--leading-tight); }
.workbench-column-head h3 span { margin-left: var(--space-1); color: var(--muted); font-size: var(--text-sm); font-weight: var(--weight-regular); }
.column-count { font-size: var(--text-xs); white-space: nowrap; padding-top: var(--space-0-5); }
.column-hint { margin: 0; font-size: var(--text-sm); line-height: var(--leading-normal); }
.column-empty { margin: 0; padding: var(--space-3); border: 1px dashed var(--line); border-radius: var(--radius-sm); background: var(--canvas); }
.credential-list { display: grid; gap: var(--space-1); flex: 0 0 auto; max-height: 34%; min-height: 0; overflow: auto; padding-right: var(--space-0-5); }
.credential-row { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: var(--space-0-5) var(--space-2); text-align: left; border: 1px solid var(--line-soft); border-radius: var(--radius-sm); background: var(--canvas); color: var(--ink); padding: var(--space-1) var(--space-2); min-height: var(--control-height); cursor: pointer; }
.credential-row strong { font-size: var(--text-base); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.credential-row small { grid-column: 1 / -1; color: var(--muted); font-size: var(--text-xs); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.credential-row .row-bind-preview { grid-column: 1 / -1; color: var(--ink-soft); font-size: var(--text-2xs); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.credential-row:hover { border-color: var(--line); }
.credential-row.active { border-color: var(--cyan-border); background: var(--cyan); }
.credential-row.readonly { border-style: dashed; }
.credential-editor { border-top: 1px solid var(--line-soft); padding-top: var(--space-2); display: grid; gap: var(--space-2); flex: 0 0 auto; }
.editor-head { display: flex; align-items: center; justify-content: space-between; gap: var(--space-2); font-size: var(--text-sm); }
.credential-basic { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: var(--space-2); }
.field-label { display: grid; gap: var(--space-1); font-size: var(--text-sm); color: var(--ink-soft); min-width: 0; }
.field-label b { color: var(--red-ink); }
.field-label input, .field-label select { width: 100%; min-width: 0; }
.source-line { margin: 0; font-size: var(--text-xs); color: var(--muted); overflow-wrap: anywhere; }
.credential-fields { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--space-2); }
.range-bindings { border: 1px dashed var(--line); border-radius: var(--radius-sm); padding: 0; margin: 0; min-width: 0; }
.range-bindings summary { display: flex; align-items: center; gap: var(--space-1-5); padding: var(--space-1-5) var(--space-2); cursor: pointer; font-size: var(--text-sm); color: var(--ink-soft); list-style: none; min-width: 0; }
.range-bindings summary::-webkit-details-marker { display: none; }
.range-bindings summary::before { content: "▸"; color: var(--muted); }
.range-bindings[open] summary::before { content: "▾"; }
.range-bindings summary strong { color: var(--ink); white-space: nowrap; }
.bound-preview { margin-left: auto; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--ink-soft); font-size: var(--text-xs); }
.range-options { border-top: 1px dashed var(--line); padding: var(--space-2) var(--space-2); display: flex; flex-wrap: wrap; gap: var(--space-1-5) var(--space-3); }
.range-choice { display: inline-flex; align-items: center; gap: var(--space-1-5); font-size: var(--text-sm); color: var(--ink-soft); }
.range-choice input { width: auto; min-height: 0; }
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
.collector-summary { display: flex; flex-wrap: wrap; gap: var(--space-1); }
.plan-warnings { margin: 0; padding-left: var(--space-4); color: var(--yellow-ink); font-size: var(--text-sm); }
.exclusive-confirm { display: flex; align-items: center; gap: var(--space-2); font-size: var(--text-sm); color: var(--yellow-ink); background: var(--yellow); border: 1px solid var(--yellow-border); border-radius: var(--radius-sm); padding: var(--space-2); }
.run-column :deep(.onboarding-run-status) { min-height: 0; padding: var(--space-2); }
@media (max-width: 900px) {
  .workbench-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); grid-template-rows: minmax(0, 1fr) minmax(0, .8fr); }
  .run-column { grid-column: 1 / -1; }
  .credential-list { max-height: 38%; }
}
</style>