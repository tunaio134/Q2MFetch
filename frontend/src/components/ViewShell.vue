<script setup lang="ts">
defineProps<{ title: string; desc: string }>()
</script>

<template>
  <section class="flex h-full min-h-0 flex-col px-8 pb-7 pt-7">
    <header class="mb-6">
      <h1 class="text-[20px] font-medium leading-tight">{{ title }}</h1>
      <p class="mt-1.5 text-[13px] text-mute">{{ desc }}</p>
    </header>
    <div class="flex min-h-0 flex-1 flex-col">
      <slot />
    </div>
  </section>
</template>
