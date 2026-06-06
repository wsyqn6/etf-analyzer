<script setup lang="ts">
interface IconProps {
  class?: string
}

defineProps<IconProps>()
</script>

<template>
  <svg v-if="$slots.default" fill="none" stroke="currentColor" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg">
    <slot />
  </svg>
</template>