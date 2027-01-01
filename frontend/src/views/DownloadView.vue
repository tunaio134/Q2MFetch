<script setup lang="ts">
import ViewShell from '../components/ViewShell.vue'
import { removeFromQueue, useQueue } from '../lib/queue'

const queue = useQueue()
</script>

<template>
  <ViewShell title="下载" desc="接收从解析页发来的链接并排队；下载、转码与进度显示将在下一步接入。">
    <div v-if="!queue.items.length" class="grid flex-1 place-items-center rounded-xl border border-dashed border-line">
      <p class="text-[13px] text-mute">队列还是空的 —— 先到「解析」页粘贴链接并发送过来</p>
    </div>

    <section v-else class="flex min-h-0 flex-1 flex-col rounded-xl border border-line bg-panel">
      <header class="border-b border-line px-4 py-3 text-[13px]">
        待下载 <span class="font-medium">{{ queue.items.length }}</span> 条
      </header>
      <ul class="min-h-0 flex-1 divide-y divide-line overflow-auto">
        <li v-for="(item, i) in queue.items" :key="item.id" class="flex items-center gap-3 px-4 py-3">
          <span class="w-6 shrink-0 text-right font-mono text-[12px] text-mute">{{ i + 1 }}</span>
          <span class="min-w-0 flex-1 truncate font-mono text-[12px]">{{ item.url }}</span>
          <span class="shrink-0 rounded-full bg-panel2 px-2 py-0.5 text-[11px] text-mute">待下载</span>
          <button
            class="grid h-7 w-7 shrink-0 place-items-center rounded-md text-[13px] text-mute transition-colors hover:bg-panel2 hover:text-ink"
            title="从队列移除"
            aria-label="从队列移除"
            @click="removeFromQueue(item.id)"
          >
            ×
          </button>
        </li>
      </ul>
    </section>
  </ViewShell>
</template>
