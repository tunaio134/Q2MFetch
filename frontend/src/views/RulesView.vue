<script setup lang="ts">
import ViewShell from '../components/ViewShell.vue'
import { t } from '../lib/i18n'
</script>

<template>
  <ViewShell :title="t('rules.title')" :desc="t('rules.desc')">
    <div class="grid flex-1 place-items-center rounded-xl border border-dashed border-line">
      <p class="text-[13px] text-mute">{{ t('rules.placeholder') }}</p>
    </div>
  </ViewShell>
</template>
