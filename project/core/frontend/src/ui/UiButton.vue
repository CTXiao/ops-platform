<script setup lang="ts">
withDefaults(
  defineProps<{
    variant?: "primary" | "ghost" | "danger";
    size?: "sm" | "md";
    disabled?: boolean;
    type?: "button" | "submit";
  }>(),
  { variant: "ghost", size: "md", disabled: false, type: "button" }
);

const emit = defineEmits<{ (event: "click", value: MouseEvent): void }>();
</script>

<template>
  <button
    :type="type"
    class="ui-button"
    :data-variant="variant"
    :data-size="size"
    :disabled="disabled"
    @click="emit('click', $event)"
  >
    <slot />
  </button>
</template>
