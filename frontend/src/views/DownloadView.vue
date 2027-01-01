<script setup lang="ts">
import ViewShell from '../components/ViewShell.vue'
</script>

<template>
  <ViewShell title="下载" desc="接收从解析页发来的链接，排队下载并实时显示进度与日志（仅音频 / 视频）。">
    <div class="grid flex-1 place-items-center rounded-xl border border-dashed border-line">
      <p class="text-[13px] text-mute">下载队列、模式与格式选择、进度列表将出现在这里</p>
    </div>
  </ViewShell>
</template>
