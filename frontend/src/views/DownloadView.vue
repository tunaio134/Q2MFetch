<script setup lang="ts">
import { computed, onActivated, onDeactivated, onUnmounted, ref } from 'vue'
import ViewShell from '../components/ViewShell.vue'
import { DownloadService } from '../../bindings/github.com/tunaio134/Q2MFetch'
import type { DownloadOptions, Task } from '../../bindings/github.com/tunaio134/Q2MFetch/models'

const opts = ref<DownloadOptions>({ dir: '', mode: 'audio', format: 'mp3' })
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

const statusLabels: Record<string, string> = {
  queued: '待下载',
  running: '下载中',
  done: '已完成',
  failed: '失败',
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
  <ViewShell title="下载" desc="选择模式与格式后开始下载，进度实时显示；完成后文件保存在选定目录。">
    <div class="flex min-h-0 flex-1 flex-col gap-4">
      <section class="rounded-xl border border-line bg-panel">
        <div class="flex flex-wrap items-center gap-x-5 gap-y-3 border-b border-line px-4 py-3">
          <div class="flex items-center gap-2">
            <span class="text-[12px] text-mute">模式</span>
            <div class="flex rounded-lg border border-line bg-panel2 p-0.5">
              <button
                class="h-7 rounded-md px-3 text-[12px] transition-colors"
                :class="opts.mode === 'audio' ? 'bg-panel font-medium text-accent' : 'text-mute hover:text-ink'"
                @click="chooseMode('audio')"
              >
                仅音频
              </button>
              <button
                class="h-7 rounded-md px-3 text-[12px] transition-colors"
                :class="opts.mode === 'video' ? 'bg-panel font-medium text-accent' : 'text-mute hover:text-ink'"
                @click="chooseMode('video')"
              >
                视频
              </button>
            </div>
          </div>

          <div v-if="opts.mode === 'audio'" class="flex items-center gap-2">
            <span class="text-[12px] text-mute">格式</span>
            <select
              v-model="opts.format"
              class="h-8 rounded-lg border border-line bg-panel2 px-2 text-[12px] text-ink outline-none focus:border-accent"
              @change="saveOptions"
            >
              <option v-for="f in formats" :key="f.value" :value="f.value">{{ f.label }}</option>
            </select>
          </div>
          <span v-else class="text-[12px] text-mute">视频模式输出 MP4（自动合并音轨）</span>
        </div>

        <div class="flex items-center gap-2 px-4 py-3">
          <span class="shrink-0 text-[12px] text-mute">保存到</span>
          <span class="min-w-0 flex-1 truncate font-mono text-[12px]" :title="opts.dir">{{ opts.dir }}</span>
          <button
            class="h-8 shrink-0 rounded-lg border border-line px-3 text-[12px] transition-colors hover:bg-panel2"
            @click="pickDir"
          >
            选择目录…
          </button>
        </div>
      </section>

      <p v-if="error" class="rounded-lg bg-danger-soft px-3 py-2 text-[12px] text-danger">{{ error }}</p>

      <section v-if="tasks.length" class="flex min-h-0 flex-1 flex-col rounded-xl border border-line bg-panel">
        <header class="flex flex-wrap items-center gap-3 border-b border-line px-4 py-3">
          <div class="text-[13px]">队列 <span class="font-medium">{{ tasks.length }}</span> 条</div>
          <div class="text-[12px] text-mute">
            排队 {{ counts.queued }} · 下载中 {{ counts.running }} · 完成 {{ counts.done }} · 失败 {{ counts.failed }}
          </div>
          <div class="ml-auto flex items-center gap-2">
            <button
              v-if="hasFinished"
              class="h-8 rounded-lg border border-line px-3 text-[12px] text-mute transition-colors hover:bg-panel2 hover:text-ink"
              @click="clearFinished"
            >
              清空已完成
            </button>
            <button
              v-if="isRunning"
              class="h-8 rounded-lg border border-line px-3 text-[12px] transition-colors hover:bg-panel2"
              @click="stop"
            >
              停止
            </button>
            <button
              v-else
              class="h-8 rounded-lg bg-accent px-4 text-[12px] font-medium text-white transition-opacity hover:opacity-90 disabled:opacity-40"
              :disabled="!counts.queued"
              @click="start"
            >
              开始下载（{{ counts.queued }}）
            </button>
          </div>
        </header>

        <ul class="min-h-0 flex-1 divide-y divide-line overflow-auto">
          <li v-for="(t, i) in tasks" :key="t.id" class="px-4 py-3">
            <div class="flex items-center gap-3">
              <span class="w-6 shrink-0 text-right font-mono text-[12px] text-mute">{{ i + 1 }}</span>
              <div class="min-w-0 flex-1">
                <div class="truncate font-mono text-[12px]">{{ t.url }}</div>

                <div v-if="t.status === 'running'" class="mt-2 flex items-center gap-3">
                  <div class="h-1.5 min-w-0 flex-1 overflow-hidden rounded-full bg-panel2">
                    <div
                      class="h-full rounded-full bg-accent transition-[width] duration-300"
                      :class="t.percent > 0 ? '' : 'animate-pulse'"
                      :style="{ width: (t.percent > 0 ? t.percent : 3) + '%' }"
                    />
                  </div>
                  <span class="shrink-0 text-[11px] text-mute">{{ progressText(t) }}</span>
                </div>

                <div v-else-if="t.status === 'done' && t.file" class="mt-1 truncate text-[11px] text-mute" :title="t.file">
                  {{ t.file }}
                </div>

                <div v-else-if="t.status === 'failed'" class="mt-1 text-[11px] text-danger">{{ t.error || '下载失败' }}</div>
              </div>

              <span
                class="shrink-0 rounded-full px-2 py-0.5 text-[11px]"
                :class="statusClasses[t.status] ?? 'bg-panel2 text-mute'"
              >
                {{ statusLabels[t.status] ?? t.status }}
              </span>

              <button
                v-if="t.status !== 'running'"
                class="grid h-7 w-7 shrink-0 place-items-center rounded-md text-[13px] text-mute transition-colors hover:bg-panel2 hover:text-ink"
                title="从队列移除"
                aria-label="从队列移除"
                @click="remove(t.id)"
              >
                ×
              </button>
            </div>
          </li>
        </ul>
      </section>

      <div v-else class="grid flex-1 place-items-center rounded-xl border border-dashed border-line">
        <p class="text-[13px] text-mute">队列还是空的 —— 先到「解析」页粘贴链接并发送过来</p>
      </div>
    </div>
  </ViewShell>
</template>
