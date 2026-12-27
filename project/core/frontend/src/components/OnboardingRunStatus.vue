<script setup lang="ts">
import { onUnmounted, ref, watch } from "vue";
import type { Execution } from "../types";
import { cancelProjectExecution, retryProjectOnboarding, watchExecution } from "../lib/store";
import TaskProgress from "./TaskProgress.vue";
import UiButton from "../ui/UiButton.vue";

const props = defineProps<{ runId: string; projectId: string; requiresConfirmation?: boolean }>();
const emit = defineEmits<{ (event: "finished", execution: Execution): void; (event: "started", execution: Execution): void }>();
const execution = ref<Execution | null>(null);
const error = ref("");
const retrying = ref(false);
const cancelling = ref(false);
const confirmExclusive = ref(false);
let subscription: { close: () => void } | undefined;
let finishedId = "";

const terminalStatuses = new Set(["success", "failed", "timeout", "skipped", "partial", "cancelled"]);

function closeSubscription(): void {
  subscription?.close();
  subscription = undefined;
}

function accept(snapshot: Execution): void {
  if (snapshot.project_id && snapshot.project_id !== props.projectId) return;
  execution.value = snapshot;
  if (terminalStatuses.has(snapshot.status) && finishedId !== snapshot.id) {
    finishedId = snapshot.id;
    emit("finished", snapshot);
  }
}

async function openRun(id: string): Promise<void> {
  closeSubscription();
  error.value = "";
  execution.value = null;
  if (!id) return;
  subscription = watchExecution(props.projectId, id, accept, (message) => { error.value = message; });
}

async function retry(): Promise<void> {
  if (!execution.value) return;
  if (props.requiresConfirmation && !confirmExclusive.value) { error.value = "重跑包含独占/高危采集器，请先确认"; return; }
  error.value = "";
  retrying.value = true;
  try {
    const root = await retryProjectOnboarding(props.projectId, execution.value.id, confirmExclusive.value);
    emit("started", root);
  } catch (reason) { error.value = String(reason); } finally { retrying.value = false; }
}
async function cancelRun(): Promise<void> {
  if (!execution.value) return;
  error.value = "";
  cancelling.value = true;
  try { await cancelProjectExecution(props.projectId, execution.value.id); }
  catch (reason) { error.value = String(reason); }
  finally { cancelling.value = false; }
}

watch(() => [props.runId, props.projectId], () => { finishedId = ""; void openRun(props.runId); }, { immediate: true });
onUnmounted(closeSubscription);
</script>

<template>
  <section class="onboarding-run-status">
    <header class="run-status-head">
      <div><p class="eyebrow">接入运行 · 单根执行</p><h3>目标级状态与失败下钻</h3></div>
      <div class="run-actions">
        <UiButton v-if="execution && !terminalStatuses.has(execution.status)" size="sm" variant="danger" :disabled="cancelling" @click="cancelRun">{{ cancelling ? "取消中…" : "取消运行" }}</UiButton>
        <UiButton v-if="execution && terminalStatuses.has(execution.status) && execution.status !== 'success'" size="sm" :disabled="retrying" @click="retry">{{ retrying ? "提交重跑…" : "重跑失败与未完成任务" }}</UiButton>
      </div>
    </header>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <label v-if="props.requiresConfirmation && execution && terminalStatuses.has(execution.status) && execution.status !== 'success'" class="exclusive-confirm"><input v-model="confirmExclusive" type="checkbox" /> 重跑继续包含独占/高危采集器，我已确认</label>
    <TaskProgress v-if="execution" :execution="execution" />
    <p v-else class="ui-hint">正在加载接入运行…</p>
  </section>
</template>

<style scoped>
.onboarding-run-status { border: 1px solid var(--line); border-radius: var(--radius); padding: var(--space-3); background: var(--surface); display: grid; gap: var(--space-2); }
.run-status-head { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); }
.run-status-head h3 { margin: var(--space-0-5) 0 0; font-size: var(--text-lg); }
.run-actions { display: flex; gap: var(--space-2); flex-wrap: wrap; justify-content: flex-end; }
.exclusive-confirm { display: flex; align-items: center; gap: var(--space-2); font-size: var(--text-base); color: var(--yellow-ink); background: var(--yellow); border: 1px solid var(--yellow-border); border-radius: var(--radius-sm); padding: var(--space-2); }
</style>