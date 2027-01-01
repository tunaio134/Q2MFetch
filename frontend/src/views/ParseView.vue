<script setup lang="ts">
import { computed, ref } from 'vue'
import ViewShell from '../components/ViewShell.vue'
import { ParseService } from '../../bindings/github.com/tunaio134/Q2MFetch'
import type { Item } from '../../bindings/github.com/tunaio134/Q2MFetch/internal/link/models'
import { enqueue } from '../lib/queue'

const emit = defineEmits<{ sent: [] }>()

const text = ref('')
const items = ref<Item[]>([])
const parsed = ref(false)
const busy = ref(false)
const error = ref('')
const sentTip = ref('')

const videos = computed(() => items.value.filter((i) => i.kind === 'video' && i.url))
const problems = computed(() => items.value.filter((i) => i.kind !== 'video'))

function kindLabel(kind: string) {
  if (kind === 'batch') return '暂不支持'
  return '无法处理'
}

async function parse() {
  if (!text.value.trim()) return
  busy.value = true
  error.value = ''
  sentTip.value = ''
  try {
    items.value = (await ParseService.Extract(text.value)) ?? []
    parsed.value = true
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  } finally {
    busy.value = false
  }
}

function send() {
  const added = enqueue(videos.value.map((i) => i.url))
  const skipped = videos.value.length - added
  sentTip.value = skipped > 0
    ? `已发送 ${added} 条到下载，${skipped} 条已在队列中`
    : `已发送 ${added} 条到下载`
  emit('sent')
}

function clearAll() {
  text.value = ''
  items.value = []
  parsed.value = false
  sentTip.value = ''
}
</script>

<template>
  <ViewShell title="解析" desc="粘贴任意文本，提取其中的 B 站视频链接（合集 / 收藏夹会展开成单个视频）并规范化为标准地址，再发送到下载。">
    <div class="flex min-h-0 flex-1 flex-col gap-4">
      <section class="rounded-xl border border-line bg-panel">
        <textarea
          v-model="text"
          class="h-[168px] w-full resize-none rounded-t-xl bg-transparent px-4 py-3.5 text-[13px] leading-relaxed text-ink outline-none placeholder:text-mute"
          placeholder="粘贴分享文案、多条链接、BV 号或合集 / 收藏夹链接，例如：&#10;【标题】 https://www.bilibili.com/video/BV1CDkfzhEW7/&#10;https://b23.tv/xxxxxxx&#10;BV1xx411c7mD&#10;合集 https://space.bilibili.com/546195/lists/1903592?type=season"
          spellcheck="false"
          @keydown.ctrl.enter="parse"
          @keydown.meta.enter="parse"
        />
        <div class="flex items-center gap-2 border-t border-line px-4 py-3">
          <span class="text-[12px] text-mute">支持 BV / av 号、完整链接、b23.tv 短链与合集、收藏夹；收藏夹与稍后再看需登录（cookie 设置后续加入）</span>
          <span class="ml-auto text-[11px] text-mute">Ctrl + Enter 解析</span>
          <button
            v-if="parsed"
            class="h-8 shrink-0 rounded-lg border border-line px-3 text-[12px] text-mute transition-colors hover:bg-panel2 hover:text-ink"
            @click="clearAll"
          >
            清空
          </button>
          <button
            class="h-8 shrink-0 rounded-lg bg-accent px-4 text-[12px] font-medium text-white transition-opacity hover:opacity-90 disabled:opacity-40"
            :disabled="busy || !text.trim()"
            @click="parse"
          >
            {{ busy ? '解析中…' : '解析' }}
          </button>
        </div>
      </section>

      <p v-if="error" class="rounded-lg bg-danger-soft px-3 py-2 text-[12px] text-danger">{{ error }}</p>

      <section v-if="parsed" class="flex min-h-0 flex-1 flex-col rounded-xl border border-line bg-panel">
        <header class="flex items-center gap-2 border-b border-line px-4 py-3">
          <div class="text-[13px]">
            识别到 <span class="font-medium">{{ videos.length }}</span> 条视频链接
            <template v-if="problems.length">
              ，<span class="text-danger">{{ problems.length }} 条需处理</span>
            </template>
          </div>
          <div class="ml-auto flex items-center gap-3">
            <span v-if="sentTip" class="text-[12px] text-ok">{{ sentTip }}</span>
            <button
              class="h-8 shrink-0 rounded-lg bg-accent px-4 text-[12px] font-medium text-white transition-opacity hover:opacity-90 disabled:opacity-40"
              :disabled="!videos.length"
              @click="send"
            >
              发送到下载（{{ videos.length }}）
            </button>
          </div>
        </header>

        <div v-if="!items.length" class="grid flex-1 place-items-center px-4 py-10 text-[13px] text-mute">
          文本里没有识别到 B 站链接
        </div>

        <ul v-else class="min-h-0 flex-1 divide-y divide-line overflow-auto">
          <li v-for="(item, i) in items" :key="i" class="px-4 py-3">
            <template v-if="item.kind === 'video'">
              <div class="flex items-center gap-3">
                <span class="w-6 shrink-0 text-right font-mono text-[12px] text-mute">{{ i + 1 }}</span>
                <div class="min-w-0 flex-1">
                  <div class="truncate font-mono text-[12px] text-ink">{{ item.url }}</div>
                  <div v-if="item.input && item.input !== item.url" class="mt-0.5 truncate text-[11px] text-mute">
                    来自 {{ item.input }}
                  </div>
                </div>
                <span class="shrink-0 rounded-full bg-ok-soft px-2 py-0.5 text-[11px] text-ok">可下载</span>
              </div>
            </template>
            <template v-else>
              <div class="flex items-center gap-3">
                <span class="w-6 shrink-0 text-right font-mono text-[12px] text-mute">{{ i + 1 }}</span>
                <div class="min-w-0 flex-1">
                  <div class="truncate font-mono text-[12px] text-mute">{{ item.input }}</div>
                  <div class="mt-0.5 truncate text-[11px] text-danger">{{ item.note || '无法处理' }}</div>
                </div>
                <span class="shrink-0 rounded-full bg-panel2 px-2 py-0.5 text-[11px] text-mute">
                  {{ kindLabel(item.kind) }}
                </span>
              </div>
            </template>
          </li>
        </ul>
      </section>

      <div v-else class="grid flex-1 place-items-center rounded-xl border border-dashed border-line">
        <p class="text-[13px] text-mute">解析结果会显示在这里，确认后再发送到下载页</p>
      </div>
    </div>
  </ViewShell>
</template>
