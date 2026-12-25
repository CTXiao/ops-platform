<script setup lang="ts">
import { computed, defineAsyncComponent, shallowRef, watch } from "vue";
import type { Asset, UIFragment } from "../types";
import { actions, cardFields, customComponent, fieldValue, inspectorSections } from "../lib/fragments";
import UiPanel from "../ui/UiPanel.vue";
import UiStatus from "../ui/UiStatus.vue";

const props = defineProps<{ fragment: UIFragment; asset: Asset }>();

const fields = computed(() => cardFields(props.fragment));
const sections = computed(() => inspectorSections(props.fragment));
const declaredActions = computed(() => actions(props.fragment));
const custom = shallowRef<ReturnType<typeof defineAsyncComponent> | null>(null);

watch(
  () => props.fragment.module,
  () => {
    const loader = customComponent(props.fragment);
    custom.value = loader ? defineAsyncComponent(loader) : null;
  },
  { immediate: true }
);
</script>

<template>
  <UiPanel :title="fragment.module" :hint="fragment.extends ? 'extends ' + fragment.extends : '模块片段'">
    <div v-if="fields.length" class="module-fields">
      <div v-for="field in fields" :key="field">
        <span>{{ field }}</span>
        <strong>{{ fieldValue(asset, field) }}</strong>
      </div>
    </div>
    <component :is="custom" v-if="custom" :asset="asset" />
    <template v-for="section in sections" :key="section.id">
      <h3>{{ section.title || section.id }}</h3>
      <div class="module-fields">
        <div v-for="field in section.fields || []" :key="field">
          <span>{{ field }}</span>
          <strong>{{ fieldValue(asset, field) }}</strong>
        </div>
      </div>
    </template>
    <div v-if="declaredActions.length" class="action-row">
      <span v-for="action in declaredActions" :key="action.id" class="ui-status">
        {{ action.title || action.id }}
        <template v-if="action.confirm"> · 确认</template>
        <template v-if="action.destructive"> · 破坏性</template>
      </span>
    </div>
    <p v-if="!fields.length && !sections.length && !declaredActions.length" class="ui-hint">该模块未声明可视字段。</p>
  </UiPanel>
</template>
