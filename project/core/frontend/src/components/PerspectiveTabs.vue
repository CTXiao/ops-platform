<script setup lang="ts">
import { availablePerspectives, setPerspective, state } from "../lib/store";

const props = withDefaults(defineProps<{ keepView?: boolean }>(), { keepView: false });
</script>

<template>
  <div v-if="availablePerspectives.length > 1" class="perspective-tabs" role="tablist" aria-label="视角">
    <button
      v-for="item in availablePerspectives"
      :key="item.id"
      class="perspective-tab"
      :class="{ active: state.perspective === item.id }"
      :title="item.hint"
      @click="setPerspective(item.id, props.keepView)"
    >
      {{ item.title }}
    </button>
  </div>
</template>
