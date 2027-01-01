<script setup lang="ts">
defineProps<{ name: 'download' | 'library' | 'rules' | 'settings' }>()
</script>

<template>
  <svg
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="1.6"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <template v-if="name === 'download'">
      <path d="M12 4v11" />
      <path d="M7.5 10.5 12 15l4.5-4.5" />
      <path d="M5 19.5h14" />
    </template>
    <template v-else-if="name === 'library'">
      <circle cx="12" cy="12" r="8.2" />
      <circle cx="12" cy="12" r="2.2" />
    </template>
    <template v-else-if="name === 'rules'">
      <path d="M3.5 12.2 11.8 3.9H20v8.2l-8.3 8.3a1.5 1.5 0 0 1-2.1 0l-6.1-6.1a1.5 1.5 0 0 1 0-2.1Z" />
      <circle cx="16" cy="8" r="1.2" />
    </template>
    <template v-else>
      <path d="M4 7h8" />
      <path d="M18 7h2" />
      <circle cx="15" cy="7" r="2" />
      <path d="M4 17h2" />
      <path d="M12 17h8" />
      <circle cx="9" cy="17" r="2" />
    </template>
  </svg>
</template>
