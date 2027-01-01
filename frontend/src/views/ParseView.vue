<script setup lang="ts">
import { computed, ref } from 'vue'
import ViewShell from '../components/ViewShell.vue'
import { DownloadService, ParseService } from '../../bindings/github.com/tunaio134/Q2MFetch'
import type { Item } from '../../bindings/github.com/tunaio134/Q2MFetch/internal/link/models'
import { t, type MessageKey } from '../lib/i18n'

const emit = defineEmits<{ sent: [] }>()

const text = ref('')
const items = ref<Item[]>([])
const parsed = ref(false)
const busy = ref(false)
const sending = ref(false)
const error = ref('')
const sentTip = ref('')

const videos = computed(() => items.value.filter((i) => i.kind === 'video' && i.url))
const problems = computed(() => items.value.filter((i) => i.kind !== 'video'))

const kindLabels: Partial<Record<string, MessageKey>> = { batch: 'parse.kind.batch' }

function kindLabel(kind: string) {
  return t(kindLabels[kind] ?? 'parse.kind.unhandled')
}

async function parse() {
  if (!text.value.trim() || busy.value) return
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

async function send() {
  if (sending.value || !videos.value.length) return
  sending.value = true
  error.value = ''
  sentTip.value = ''
  try {
    const urls = videos.value.map((i) => i.url)
    const added = (await DownloadService.Add(urls)) ?? 0
    const skipped = urls.length - added
    if (added > 0) {
      sentTip.value = skipped > 0 ? t('parse.sentAddedSkipped', { n: added, k: skipped }) : t('parse.sentAdded', { n: added })
      emit('sent')
    } else {
      sentTip.value = t('parse.alreadyQueued')
    }
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  } finally {
    sending.value = false
  }
}

function clearAll() {
  text.value = ''
  items.value = []
  parsed.value = false
  sentTip.value = ''
}
</script>

<template>
  <ViewShell :title="t('parse.title')" :desc="t('parse.desc')">
    <div class="flex min-h-0 flex-1 flex-col gap-4">
      <section class="rounded-xl border border-line bg-panel">
        <textarea
          v-model="text"
          class="h-[168px] w-full resize-none rounded-t-xl bg-transparent px-4 py-3.5 text-[13px] leading-relaxed text-ink outline-none placeholder:text-mute"
          :placeholder="t('parse.placeholder')"
          spellcheck="false"
          @keydown.ctrl.enter="parse"
          @keydown.meta.enter="parse"
        />
        <div class="flex items-center gap-2 border-t border-line px-4 py-3">
          <span class="text-[12px] text-mute">{{ t('parse.hint') }}</span>
          <span class="ml-auto text-[11px] text-mute">{{ t('parse.shortcut') }}</span>
          <button
            v-if="parsed"
            class="h-8 shrink-0 rounded-lg border border-line px-3 text-[12px] text-mute transition-colors hover:bg-panel2 hover:text-ink"
            @click="clearAll"
          >
            {{ t('parse.clear') }}
          </button>
          <button
            class="h-8 shrink-0 rounded-lg bg-accent px-4 text-[12px] font-medium text-white transition-opacity hover:opacity-90 disabled:opacity-40"
            :disabled="busy || !text.trim()"
            @click="parse"
          >
            {{ busy ? t('parse.parsing') : t('parse.parse') }}
          </button>
        </div>
      </section>

      <p v-if="error" class="rounded-lg bg-danger-soft px-3 py-2 text-[12px] text-danger">{{ error }}</p>

      <section v-if="parsed" class="flex min-h-0 flex-1 flex-col rounded-xl border border-line bg-panel">
        <header class="flex items-center gap-2 border-b border-line px-4 py-3">
          <div class="text-[13px]">
            {{ t('parse.recognized', { n: videos.length }) }}
            <template v-if="problems.length">
              ，<span class="text-danger">{{ t('parse.problems', { n: problems.length }) }}</span>
            </template>
          </div>
          <div class="ml-auto flex items-center gap-3">
            <span v-if="sentTip" class="text-[12px] text-ok">{{ sentTip }}</span>
            <button
              class="h-8 shrink-0 rounded-lg bg-accent px-4 text-[12px] font-medium text-white transition-opacity hover:opacity-90 disabled:opacity-40"
              :disabled="!videos.length || sending"
              @click="send"
            >
              {{ sending ? t('parse.sending') : t('parse.send', { n: videos.length }) }}
            </button>
          </div>
        </header>

        <div v-if="!items.length" class="grid flex-1 place-items-center px-4 py-10 text-[13px] text-mute">
          {{ t('parse.noLinks') }}
        </div>

        <ul v-else class="min-h-0 flex-1 divide-y divide-line overflow-auto">
          <li v-for="(item, i) in items" :key="i" class="px-4 py-3">
            <template v-if="item.kind === 'video'">
              <div class="flex items-center gap-3">
                <span class="w-6 shrink-0 text-right font-mono text-[12px] text-mute">{{ i + 1 }}</span>
                <div class="min-w-0 flex-1">
                  <div class="truncate font-mono text-[12px] text-ink">{{ item.url }}</div>
                  <div v-if="item.input && item.input !== item.url" class="mt-0.5 truncate text-[11px] text-mute">
                    {{ t('parse.from', { input: item.input }) }}
                  </div>
                </div>
                <span class="shrink-0 rounded-full bg-ok-soft px-2 py-0.5 text-[11px] text-ok">{{ t('parse.downloadable') }}</span>
              </div>
            </template>
            <template v-else>
              <div class="flex items-center gap-3">
                <span class="w-6 shrink-0 text-right font-mono text-[12px] text-mute">{{ i + 1 }}</span>
                <div class="min-w-0 flex-1">
                  <div class="truncate font-mono text-[12px] text-mute">{{ item.input }}</div>
                  <div class="mt-0.5 truncate text-[11px] text-danger">{{ item.note || t('parse.kind.unhandled') }}</div>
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
        <p class="text-[13px] text-mute">{{ t('parse.emptyResult') }}</p>
      </div>
    </div>
  </ViewShell>
</template>
