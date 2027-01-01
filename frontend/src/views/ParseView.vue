<script setup lang="ts">
import { onMounted, ref } from 'vue'
import ViewShell from '../components/ViewShell.vue'
</script>

<template>
  <ViewShell title="解析" desc="粘贴任意文本，提取其中的 B 站视频 / 合集 / 收藏夹链接，整理后才能发送到下载队列。">
    <div class="grid flex-1 place-items-center rounded-xl border border-dashed border-line">
      <p class="text-[13px] text-mute">链接输入框、提取结果与「发送到下载」按钮将出现在这里</p>
    </div>
  </ViewShell>
</template>
