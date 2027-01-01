<script setup lang="ts">
import { computed, onActivated, onDeactivated, onUnmounted, ref } from 'vue'
import ViewShell from '../components/ViewShell.vue'
import { LibraryService } from '../../bindings/github.com/tunaio134/Q2MFetch'
import { DownloadService } from '../../bindings/github.com/tunaio134/Q2MFetch'
import type { DownloadOptions, LibraryState, Task } from '../../bindings/github.com/tunaio134/Q2MFetch/models'
import { t, type MessageKey } from '../lib/i18n'

const opts = ref<DownloadOptions>({ target: 'temp', libraryId: '', tempDir: '', dir: '', mode: 'audio', format: 'mp3' })
const libraries = ref<LibraryState>({ libraries: [], activeId: '' })
const tasks = ref<Task[]>([])
const error = ref('')

const formats = [
  { value: 'mp3', label: 'MP3' },
  { value: 'flac', label: 'FLAC' },
  { value: 'm4a', label: 'M4A' },
  { value: 'opus', label: 'Opus' },
  { value: 'wav', label: 'WAV' },
]

const counts = computed(() => {
  const c = { queued: 0, running: 0, done: 0, failed: 0 }
  for (const t of tasks.value) {
    if (t.status === 'queued') c.queued++
    else if (t.status === 'running') c.running++
    else if (t.status === 'done') c.done++
    else if (t.status === 'failed') c.failed++
  }
  return c
})
const isRunning = computed(() => counts.value.running > 0)
const hasFinished = computed(() => counts.value.done + counts.value.failed > 0)

const statusKeys: Record<string, MessageKey> = {
  queued: 'download.status.queued',
  running: 'download.status.running',
  done: 'download.status.done',
  failed: 'download.status.failed',
}
function statusLabel(status: string) {
  return t(statusKeys[status] ?? 'download.status.queued')
}
const statusClasses: Record<string, string> = {
  queued: 'bg-panel2 text-mute',
  running: 'bg-accent-soft text-accent',
  done: 'bg-ok-soft text-ok',
  failed: 'bg-danger-soft text-danger',
}

let timer: number | undefined

function msg(e: unknown) {
  return e instanceof Error ? e.message : String(e)
}

async function refresh() {
  try {
    tasks.value = (await DownloadService.List()) ?? []
  } catch {
    // 轮询期间的瞬时错误忽略，下一次再取
  }
}

async function loadOptions() {
  try {
    opts.value = await DownloadService.Options()
    libraries.value = await LibraryService.State()
  } catch (e) {
    error.value = msg(e)
  }
}

async function saveOptions() {
  error.value = ''
  try {
    opts.value = await DownloadService.SetOptions({ ...opts.value })
  } catch (e) {
    error.value = msg(e)
    await loadOptions()
  }
}

async function chooseMode(mode: string) {
  if (opts.value.mode === mode) return
  opts.value.mode = mode
  await saveOptions()
}

async function chooseTarget(target: string) {
  if (opts.value.target === target) return
  const next = { ...opts.value, target }
  if (target === 'library' && !next.libraryId) {
    next.libraryId = libraries.value.activeId || libraries.value.libraries?.[0]?.id || ''
  }
  opts.value = next
  await saveOptions()
}

async function chooseLibrary(id: string) {
  if (opts.value.libraryId === id) return
  opts.value = { ...opts.value, libraryId: id }
  await saveOptions()
}

async function pickDir() {
  error.value = ''
  try {
    opts.value = await DownloadService.PickDir()
  } catch (e) {
    error.value = msg(e)
  }
}

async function start() {
  error.value = ''
  try {
    await DownloadService.Start()
    await refresh()
  } catch (e) {
    error.value = msg(e)
  }
}

async function stop() {
  error.value = ''
  try {
    await DownloadService.Stop()
    await refresh()
  } catch (e) {
    error.value = msg(e)
  }
}

async function clearFinished() {
  try {
    await DownloadService.ClearFinished()
    await refresh()
  } catch (e) {
    error.value = msg(e)
  }
}

async function remove(id: number) {
  error.value = ''
  try {
    await DownloadService.Remove(id)
    await refresh()
  } catch (e) {
    error.value = msg(e)
  }
}

function startPolling() {
  stopPolling()
  refresh()
  timer = window.setInterval(refresh, 500)
}

function stopPolling() {
  if (timer !== undefined) {
    window.clearInterval(timer)
    timer = undefined
  }
}

onActivated(() => {
  loadOptions()
  startPolling()
})
onDeactivated(stopPolling)
onUnmounted(stopPolling)

function fmtSize(bytes: number) {
  if (!bytes) return '0 B'
  if (bytes >= 1024 ** 3) return (bytes / 1024 ** 3).toFixed(2) + ' GiB'
  if (bytes >= 1024 ** 2) return (bytes / 1024 ** 2).toFixed(1) + ' MiB'
  if (bytes >= 1024) return Math.round(bytes / 1024) + ' KiB'
  return bytes + ' B'
}

function progressText(t: Task) {
  const parts: string[] = []
  if (t.percent > 0) parts.push(t.percent.toFixed(0) + '%')
  parts.push(fmtSize(t.size))
  if (t.speed) parts.push(t.speed)
  return parts.join(' · ')
}
</script>

<template>
  <ViewShell :title="t('download.title')" :desc="t('download.desc')">
    <div class="flex min-h-0 flex-1 flex-col gap-4">
      <section class="rounded-xl border border-line bg-panel">
        <div class="flex flex-wrap items-center gap-x-5 gap-y-3 border-b border-line px-4 py-3">
          <div class="flex items-center gap-2">
            <span class="text-[12px] text-mute">{{ t('download.mode') }}</span>
            <div class="flex rounded-lg border border-line bg-panel2 p-0.5">
              <button
                class="h-7 rounded-md px-3 text-[12px] transition-colors"
                :class="opts.mode === 'audio' ? 'bg-panel font-medium text-accent' : 'text-mute hover:text-ink'"
                @click="chooseMode('audio')"
              >
                {{ t('download.audioOnly') }}
              </button>
              <button
                class="h-7 rounded-md px-3 text-[12px] transition-colors"
                :class="opts.mode === 'video' ? 'bg-panel font-medium text-accent' : 'text-mute hover:text-ink'"
                @click="chooseMode('video')"
              >
                {{ t('download.video') }}
              </button>
            </div>
          </div>

          <div v-if="opts.mode === 'audio'" class="flex items-center gap-2">
            <span class="text-[12px] text-mute">{{ t('download.format') }}</span>
            <select
              v-model="opts.format"
              class="h-8 rounded-lg border border-line bg-panel2 px-2 text-[12px] text-ink outline-none focus:border-accent"
              @change="saveOptions"
            >
              <option v-for="f in formats" :key="f.value" :value="f.value">{{ f.label }}</option>
            </select>
          </div>
          <span v-else class="text-[12px] text-mute">{{ t('download.videoNote') }}</span>
        </div>

        <div class="flex flex-wrap items-center gap-x-3 gap-y-2 border-t border-line px-4 py-3">
          <span class="shrink-0 text-[12px] text-mute">{{ t('download.saveTo') }}</span>
          <div class="flex shrink-0 rounded-lg border border-line bg-panel2 p-0.5">
            <button
              class="h-7 rounded-md px-3 text-[12px] transition-colors"
              :class="opts.target === 'library' ? 'bg-panel font-medium text-accent' : 'text-mute hover:text-ink'"
              @click="chooseTarget('library')"
            >
              {{ t('download.target.library') }}
            </button>
            <button
              class="h-7 rounded-md px-3 text-[12px] transition-colors"
              :class="opts.target === 'temp' ? 'bg-panel font-medium text-accent' : 'text-mute hover:text-ink'"
              @click="chooseTarget('temp')"
            >
              {{ t('download.target.temp') }}
            </button>
          </div>

          <template v-if="opts.target === 'library'">
            <template v-if="libraries.libraries && libraries.libraries.length">
              <select
                class="h-8 min-w-0 max-w-[220px] rounded-lg border border-line bg-panel2 px-2 text-[12px] text-ink outline-none focus:border-accent"
                :value="opts.libraryId"
                @change="chooseLibrary(($event.target as HTMLSelectElement).value)"
              >
                <option v-for="lib in libraries.libraries" :key="lib.id" :value="lib.id">{{ lib.name }}</option>
              </select>
              <span class="min-w-0 flex-1 truncate font-mono text-[11px] text-mute" :title="opts.dir">{{ opts.dir }}</span>
            </template>
            <span v-else class="min-w-0 flex-1 text-[12px] text-mute">{{ t('download.noLibraries') }}</span>
          </template>

          <template v-else>
            <span class="min-w-0 flex-1 truncate font-mono text-[12px]" :title="opts.tempDir">{{ opts.tempDir }}</span>
            <button
              class="h-8 shrink-0 rounded-lg border border-line px-3 text-[12px] transition-colors hover:bg-panel2"
              @click="pickDir"
            >
              {{ t('download.chooseFolder') }}
            </button>
          </template>
        </div>
      </section>

      <p v-if="error" class="rounded-lg bg-danger-soft px-3 py-2 text-[12px] text-danger">{{ error }}</p>

      <section v-if="tasks.length" class="flex min-h-0 flex-1 flex-col rounded-xl border border-line bg-panel">
        <header class="flex flex-wrap items-center gap-3 border-b border-line px-4 py-3">
          <div class="text-[13px]">{{ t('download.queueCount', { n: tasks.length }) }}</div>
          <div class="text-[12px] text-mute">
            {{ t('download.counts', counts) }}
          </div>
          <div class="ml-auto flex items-center gap-2">
            <button
              v-if="hasFinished"
              class="h-8 rounded-lg border border-line px-3 text-[12px] text-mute transition-colors hover:bg-panel2 hover:text-ink"
              @click="clearFinished"
            >
              {{ t('download.clearFinished') }}
            </button>
            <button
              v-if="isRunning"
              class="h-8 rounded-lg border border-line px-3 text-[12px] transition-colors hover:bg-panel2"
              @click="stop"
            >
              {{ t('download.stop') }}
            </button>
            <button
              v-else
              class="h-8 rounded-lg bg-accent px-4 text-[12px] font-medium text-white transition-opacity hover:opacity-90 disabled:opacity-40"
              :disabled="!counts.queued"
              @click="start"
            >
              {{ t('download.start', { n: counts.queued }) }}
            </button>
          </div>
        </header>

        <ul class="min-h-0 flex-1 divide-y divide-line overflow-auto">
          <li v-for="(task, i) in tasks" :key="task.id" class="px-4 py-3">
            <div class="flex items-center gap-3">
              <span class="w-6 shrink-0 text-right font-mono text-[12px] text-mute">{{ i + 1 }}</span>
              <div class="min-w-0 flex-1">
                <div class="truncate font-mono text-[12px]">{{ task.url }}</div>

                <div v-if="task.status === 'running'" class="mt-2 flex items-center gap-3">
                  <div class="h-1.5 min-w-0 flex-1 overflow-hidden rounded-full bg-panel2">
                    <div
                      class="h-full rounded-full bg-accent transition-[width] duration-300"
                      :class="task.percent > 0 ? '' : 'animate-pulse'"
                      :style="{ width: (task.percent > 0 ? task.percent : 3) + '%' }"
                    />
                  </div>
                  <span class="shrink-0 text-[11px] text-mute">{{ progressText(task) }}</span>
                </div>

                <div v-else-if="task.status === 'done' && task.file" class="mt-1 truncate text-[11px] text-mute" :title="task.file">
                  {{ task.file }}
                </div>

                <div v-else-if="task.status === 'failed'" class="mt-1 text-[11px] text-danger">{{ task.error || t('download.failedDefault') }}</div>
              </div>

              <span
                class="shrink-0 rounded-full px-2 py-0.5 text-[11px]"
                :class="statusClasses[task.status] ?? 'bg-panel2 text-mute'"
              >
                {{ statusLabel(task.status) }}
              </span>

              <button
                v-if="task.status !== 'running'"
                class="grid h-7 w-7 shrink-0 place-items-center rounded-md text-[13px] text-mute transition-colors hover:bg-panel2 hover:text-ink"
                :title="t('download.removeTask')"
                :aria-label="t('download.removeTask')"
                @click="remove(task.id)"
              >
                ×
              </button>
            </div>
          </li>
        </ul>
      </section>

      <div v-else class="grid flex-1 place-items-center rounded-xl border border-dashed border-line">
        <p class="text-[13px] text-mute">{{ t('download.emptyQueue') }}</p>
      </div>
    </div>
  </ViewShell>
</template>
