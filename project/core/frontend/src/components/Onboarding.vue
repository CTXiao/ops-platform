<script setup lang="ts">
import { reactive, ref } from "vue";
import { createObject } from "../lib/api";
import { loadAll, state } from "../lib/store";
import UiButton from "../ui/UiButton.vue";

const form = reactive({ name: "", code: "", owner: "", customer: "" });
const submitting = ref(false);
const error = ref("");

async function submit(): Promise<void> {
  const name = form.name.trim();
  const code = form.code.trim();
  if (!name || !code) {
    error.value = "项目名称和项目编码必填";
    return;
  }
  submitting.value = true;
  error.value = "";
  try {
    await createObject({
      object_type: "project",
      identity_key: code,
      name,
      labels: { owner: form.owner.trim() || "未指定", customer: form.customer.trim() || "未指定" }
    });
    form.name = "";
    form.code = "";
    await loadAll();
  } catch (reason) {
    error.value = String(reason);
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <main class="onboarding-shell">
    <section class="onboarding-card">
      <p class="eyebrow">Ops Platform</p>
      <h1>开始接维</h1>
      <p class="ui-hint">还没有项目。创建项目并完成初始化后，采集入口、对象与功能才会出现。</p>
      <p v-if="state.error || error" class="error" role="alert">{{ state.error || error }}</p>
      <form class="onboarding-form" @submit.prevent="submit">
        <label>项目名称<input v-model="form.name" placeholder="例如：华东移动云项目" /></label>
        <label>项目编码<input v-model="form.code" placeholder="项目唯一编码，例如 PRJ-001" /></label>
        <label>负责人<input v-model="form.owner" placeholder="可选" /></label>
        <label>客户<input v-model="form.customer" placeholder="可选" /></label>
        <div class="action-row">
          <UiButton variant="primary" type="submit" :disabled="submitting">{{ submitting ? "创建中…" : "创建项目" }}</UiButton>
          <UiButton disabled title="导入交接包暂未开放">导入交接包（暂未开放）</UiButton>
        </div>
      </form>
    </section>
  </main>
</template>
