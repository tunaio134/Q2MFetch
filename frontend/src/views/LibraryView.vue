<script setup lang="ts">
import { computed, onActivated, reactive, ref, watch } from 'vue'
import ViewShell from '../components/ViewShell.vue'
import { LibraryService } from '../../bindings/github.com/tunaio134/Q2MFetch'
import type { LibraryState } from '../../bindings/github.com/tunaio134/Q2MFetch/models'
import type { ApplyReport, MediaFile, PlanRow } from '../../bindings/github.com/tunaio134/Q2MFetch/internal/library/models'
import { t } from '../lib/i18n'

const state = ref<LibraryState>({ libraries: [], activeId: '' })
const files = ref<MediaFile[]>([])
const selected = ref<string[]>([])
const loading = ref(false)
const error = ref('')
const notice = ref('')
const failures = ref<{ path: string; error: string }[]>([])

const patch = reactive({
  title: '',
  artist: '',
  album: '',
  albumArtist: '',
  year: '',
  genre: '',
  trackStart: '',
})
const tpl = ref('')

const previewRows = ref<PlanRow[]>([])
const previewing = ref(false)
const applying = ref(false)

const activeLib = computed(() => (state.value.libraries ?? []).find((l) => l.id === state.value.activeId) ?? null)
const activeID = computed(() => state.value.activeId)
const allChecked = computed(() => files.value.length > 0 && selected.value.length === files.value.length)
const pendingRows = computed(() => previewRows.value.filter((r) => r.changed || r.renamed))

function msg(e: unknown) {
  return e instanceof Error ? e.message : String(e)
}

let loadSeq = 0

async function loadFiles() {
  const seq = ++loadSeq
  if (!activeID.value) {
    files.value = []
    selected.value = []
    loading.value = false
    return
  }
  loading.value = true
  error.value = ''
  // 切换 / 刷新时先清掉旧列表，避免上一个媒体库的文件继续显示。
  files.value = []
  try {
    const list = (await LibraryService.ListFiles()) ?? []
    if (seq !== loadSeq) return
    files.value = list
    const existing = new Set(list.map((f) => f.path))
    selected.value = selected.value.filter((p) => existing.has(p))
  } catch (e) {
    if (seq !== loadSeq) return
    error.value = msg(e)
  } finally {
    if (seq === loadSeq) loading.value = false
  }
}

async function refreshState() {
  try {
    state.value = await LibraryService.State()
  } catch (e) {
    error.value = msg(e)
  }
}

async function pickLibrary() {
  error.value = ''
  notice.value = ''
  try {
    state.value = await LibraryService.PickLibrary()
    selected.value = []
    await loadFiles()
  } catch (e) {
    error.value = msg(e)
  }
}

async function selectLibrary(id: string) {
  if (id === state.value.activeId) return
  error.value = ''
  notice.value = ''
  try {
    state.value = await LibraryService.SelectLibrary(id)
    selected.value = []
    await loadFiles()
  } catch (e) {
    error.value = msg(e)
  }
}

async function removeLibrary() {
  const lib = activeLib.value
  if (!lib) return
  if (!window.confirm(t('library.removeConfirm', { name: lib.name }))) return
  error.value = ''
  notice.value = ''
  try {
    state.value = await LibraryService.RemoveLibrary(lib.id)
    selected.value = []
    await loadFiles()
  } catch (e) {
    error.value = msg(e)
  }
}

function toggle(path: string) {
  const i = selected.value.indexOf(path)
  if (i >= 0) selected.value.splice(i, 1)
  else selected.value.push(path)
}

function toggleAll() {
  if (allChecked.value) selected.value = []
  else selected.value = files.value.map((f) => f.path)
}

let previewTimer: number | undefined
function schedulePreview() {
  if (previewTimer !== undefined) window.clearTimeout(previewTimer)
  previewTimer = window.setTimeout(runPreview, 280)
}

async function runPreview() {
  if (!selected.value.length) {
    previewRows.value = []
    previewing.value = false
    return
  }
  previewing.value = true
  try {
    const plan = await LibraryService.Preview(buildRequest())
    previewRows.value = plan.rows ?? []
  } catch (e) {
    error.value = msg(e)
  } finally {
    previewing.value = false
  }
}

function buildRequest() {
  return {
    paths: [...selected.value],
    patch: { ...patch, trackStart: Number(patch.trackStart) || 0 },
    renameTemplate: tpl.value,
  }
}

async function apply() {
  if (!selected.value.length || applying.value) return
  error.value = ''
  notice.value = ''
  failures.value = []
  applying.value = true
  try {
    const report: ApplyReport = await LibraryService.Apply(buildRequest())
    notice.value = t('library.notice', { total: report.total, updated: report.updated, renamed: report.renamed })
    failures.value = (report.failed ?? []).map((f) => ({ path: f.path, error: f.error }))
    if (!failures.value.length) {
      selected.value = []
      resetForm()
    }
    await loadFiles()
  } catch (e) {
    error.value = msg(e)
  } finally {
    applying.value = false
  }
}

function resetForm() {
  patch.title = ''
  patch.artist = ''
  patch.album = ''
  patch.albumArtist = ''
  patch.year = ''
  patch.genre = ''
  patch.trackStart = ''
  tpl.value = ''
}

watch([selected, patch, tpl], schedulePreview, { deep: true })

onActivated(async () => {
  await refreshState()
  await loadFiles()
})

function fmtDuration(sec: number) {
  if (!sec) return ''
  const s = Math.round(sec)
  const m = Math.floor(s / 60)
  const r = s % 60
  return `${m}:${String(r).padStart(2, '0')}`
}

function fmtSize(bytes: number) {
  if (!bytes) return ''
  if (bytes >= 1024 ** 3) return (bytes / 1024 ** 3).toFixed(2) + ' GiB'
  if (bytes >= 1024 ** 2) return (bytes / 1024 ** 2).toFixed(1) + ' MiB'
  if (bytes >= 1024) return Math.round(bytes / 1024) + ' KiB'
  return bytes + ' B'
}

function tagSummary(r: PlanRow) {
  const parts: string[] = []
  if (r.changed) {
    if (r.artist) parts.push(`${t('library.field.artist')} ${r.artist}`)
    if (r.album) parts.push(`${t('library.field.album')} ${r.album}`)
    if (r.title) parts.push(`${t('library.field.title')} ${r.title}`)
    if (r.year) parts.push(`${t('library.field.year')} ${r.year}`)
    if (r.track) parts.push(t('library.track', { value: r.track }))
  }
  return parts.join(' · ')
}
</script>

<template>
  <ViewShell :title="t('library.title')" :desc="t('library.desc')">
    <div class="flex min-h-0 flex-1 flex-col gap-4">
      <section class="flex flex-wrap items-center gap-3 rounded-xl border border-line bg-panel px-4 py-3">
        <span class="text-[12px] text-mute">{{ t('library.label') }}</span>
        <select
          v-if="state.libraries && state.libraries.length"
          class="h-8 min-w-0 max-w-[260px] rounded-lg border border-line bg-panel2 px-2 text-[12px] text-ink outline-none focus:border-accent"
          :value="state.activeId"
          @change="selectLibrary(($event.target as HTMLSelectElement).value)"
        >
          <option v-for="lib in state.libraries" :key="lib.id" :value="lib.id">{{ lib.name }}</option>
        </select>
        <span v-else class="text-[12px] text-mute">{{ t('library.none') }}</span>

        <span v-if="activeLib" class="min-w-0 flex-1 truncate font-mono text-[11px] text-mute" :title="activeLib.path">
          {{ activeLib.path }}
        </span>
        <span v-else class="flex-1" />

        <div class="flex items-center gap-2">
          <button
            class="h-8 rounded-lg border border-line px-3 text-[12px] transition-colors hover:bg-panel2 disabled:opacity-40"
            :disabled="loading || !activeLib"
            @click="loadFiles"
          >
            {{ loading ? t('library.scanning') : t('library.refresh') }}
          </button>
          <button
            v-if="activeLib"
            class="h-8 rounded-lg border border-line px-3 text-[12px] text-mute transition-colors hover:bg-panel2 hover:text-ink"
            @click="removeLibrary"
          >
            {{ t('library.remove') }}
          </button>
          <button
            class="h-8 rounded-lg bg-accent px-4 text-[12px] font-medium text-white transition-opacity hover:opacity-90"
            @click="pickLibrary"
          >
            {{ t('library.add') }}
          </button>
        </div>
      </section>

      <p v-if="error" class="rounded-lg bg-danger-soft px-3 py-2 text-[12px] text-danger">{{ error }}</p>
      <div v-if="notice" class="rounded-lg bg-ok-soft px-3 py-2 text-[12px] text-ok">
        {{ notice }}
        <ul v-if="failures.length" class="mt-1 space-y-0.5 text-danger">
          <li v-for="f in failures" :key="f.path" class="truncate" :title="f.path">{{ f.path.split(/[\\/]/).pop() }}：{{ f.error }}</li>
        </ul>
      </div>

      <!-- 未添加媒体库 -->
      <div v-if="!(state.libraries && state.libraries.length)" class="grid flex-1 place-items-center rounded-xl border border-dashed border-line">
        <div class="text-center">
          <p class="text-[13px]">{{ t('library.emptyTitle') }}</p>
          <p class="mt-1 text-[12px] text-mute">{{ t('library.emptyDesc') }}</p>
          <button
            class="mt-4 h-8 rounded-lg bg-accent px-4 text-[12px] font-medium text-white transition-opacity hover:opacity-90"
            @click="pickLibrary"
          >
            {{ t('library.add') }}
          </button>
        </div>
      </div>

      <div v-else class="flex min-h-0 flex-1 gap-4">
        <!-- 文件表格 -->
        <section class="flex min-w-0 flex-1 flex-col rounded-xl border border-line bg-panel">
          <header class="flex items-center gap-3 border-b border-line px-4 py-2.5">
            <label class="flex items-center gap-2 text-[12px] text-mute">
              <input type="checkbox" class="accent-[var(--accent)]" :checked="allChecked" :disabled="!files.length" @change="toggleAll" />
              {{ t('library.selectAll') }}
            </label>
            <span class="text-[12px] text-mute">{{ loading ? t('library.scanning') : t('library.fileCount', { n: files.length }) }}</span>
            <span v-if="selected.length" class="ml-auto text-[12px] text-accent">{{ t('library.selectedCount', { n: selected.length }) }}</span>
          </header>

          <!-- 扫描进度条 -->
          <div v-if="loading" class="relative h-0.5 shrink-0 overflow-hidden bg-line/60">
            <div class="loading-bar absolute inset-y-0 w-1/3 rounded-full bg-accent"></div>
          </div>

          <div v-if="loading" class="grid flex-1 place-items-center">
            <div class="flex flex-col items-center gap-2.5 text-[12px] text-mute">
              <span class="h-5 w-5 animate-spin rounded-full border-2 border-line border-t-accent"></span>
              <span>{{ t('library.scanning') }}</span>
            </div>
          </div>
          <div v-else-if="!files.length" class="grid flex-1 place-items-center">
            <p class="text-[13px] text-mute">{{ t('library.noFiles') }}</p>
          </div>
          <div v-else class="min-h-0 flex-1 overflow-auto">
            <table class="w-full border-collapse text-left text-[12px]">
              <thead class="sticky top-0 z-10 bg-panel text-[11px] text-mute">
                <tr class="border-b border-line">
                  <th class="w-9 px-3 py-2 font-normal"></th>
                  <th class="px-2 py-2 font-normal">{{ t('library.col.file') }}</th>
                  <th class="px-2 py-2 font-normal">{{ t('library.col.artist') }}</th>
                  <th class="px-2 py-2 font-normal">{{ t('library.col.album') }}</th>
                  <th class="w-16 px-2 py-2 font-normal">{{ t('library.col.duration') }}</th>
                  <th class="w-20 px-3 py-2 font-normal">{{ t('library.col.size') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="f in files"
                  :key="f.path"
                  class="cursor-pointer border-b border-line/60 transition-colors hover:bg-panel2"
                  :class="selected.includes(f.path) ? 'bg-accent-soft/60' : ''"
                  @click="toggle(f.path)"
                >
                  <td class="px-3 py-2">
                    <input
                      type="checkbox"
                      class="accent-[var(--accent)]"
                      :checked="selected.includes(f.path)"
                      @click.stop="toggle(f.path)"
                    />
                  </td>
                  <td class="max-w-0 px-2 py-2">
                    <div class="truncate" :title="f.name">{{ f.name }}</div>
                    <div v-if="f.title !== f.name.replace(/\.[^.]+$/, '')" class="mt-0.5 truncate text-[11px] text-mute" :title="f.title">
                      {{ t('library.titlePrefix', { title: f.title }) }}
                    </div>
                  </td>
                  <td class="max-w-0 px-2 py-2">
                    <div class="truncate" :title="f.artist">{{ f.artist || '—' }}</div>
                  </td>
                  <td class="max-w-0 px-2 py-2">
                    <div class="truncate" :title="f.album">{{ f.album || '—' }}</div>
                  </td>
                  <td class="px-2 py-2 text-mute">{{ fmtDuration(f.duration) || '—' }}</td>
                  <td class="px-3 py-2 text-mute">{{ fmtSize(f.size) || '—' }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <!-- 批量面板 -->
        <aside v-if="selected.length" class="flex w-[320px] shrink-0 flex-col overflow-hidden rounded-xl border border-line bg-panel">
          <header class="flex items-center justify-between border-b border-line px-4 py-2.5">
            <span class="text-[13px]">{{ t('library.batchTitle', { n: selected.length }) }}</span>
            <button class="text-[12px] text-mute hover:text-ink" @click="selected = []">{{ t('library.cancelSelection') }}</button>
          </header>

          <div class="flex flex-col gap-2.5 border-b border-line px-4 py-3">
            <p class="text-[11px] text-mute">{{ t('library.batchHint') }}</p>
            <div class="grid grid-cols-2 gap-2">
              <label class="flex flex-col gap-1 text-[11px] text-mute">
                {{ t('library.field.artist') }}
                <input v-model="patch.artist" class="h-8 rounded-lg border border-line bg-panel2 px-2 text-[12px] text-ink outline-none focus:border-accent" :placeholder="t('library.unchanged')" />
              </label>
              <label class="flex flex-col gap-1 text-[11px] text-mute">
                {{ t('library.field.album') }}
                <input v-model="patch.album" class="h-8 rounded-lg border border-line bg-panel2 px-2 text-[12px] text-ink outline-none focus:border-accent" :placeholder="t('library.unchanged')" />
              </label>
              <label class="flex flex-col gap-1 text-[11px] text-mute">
                {{ t('library.field.albumArtist') }}
                <input v-model="patch.albumArtist" class="h-8 rounded-lg border border-line bg-panel2 px-2 text-[12px] text-ink outline-none focus:border-accent" :placeholder="t('library.unchanged')" />
              </label>
              <label class="flex flex-col gap-1 text-[11px] text-mute">
                {{ t('library.field.title') }}
                <input v-model="patch.title" class="h-8 rounded-lg border border-line bg-panel2 px-2 text-[12px] text-ink outline-none focus:border-accent" :placeholder="t('library.unchanged')" />
              </label>
              <label class="flex flex-col gap-1 text-[11px] text-mute">
                {{ t('library.field.year') }}
                <input v-model="patch.year" class="h-8 rounded-lg border border-line bg-panel2 px-2 text-[12px] text-ink outline-none focus:border-accent" :placeholder="t('library.unchanged')" />
              </label>
              <label class="flex flex-col gap-1 text-[11px] text-mute">
                {{ t('library.field.genre') }}
                <input v-model="patch.genre" class="h-8 rounded-lg border border-line bg-panel2 px-2 text-[12px] text-ink outline-none focus:border-accent" :placeholder="t('library.unchanged')" />
              </label>
              <label class="flex flex-col gap-1 text-[11px] text-mute">
                {{ t('library.field.trackStart') }}
                <input
                  v-model="patch.trackStart"
                  type="number"
                  min="1"
                  class="h-8 rounded-lg border border-line bg-panel2 px-2 text-[12px] text-ink outline-none focus:border-accent"
                  :placeholder="t('library.unchanged')"
                />
              </label>
            </div>

            <label class="flex flex-col gap-1 text-[11px] text-mute">
               {{ t('library.tplLabel') }}
              <input
                v-model="tpl"
                class="h-8 rounded-lg border border-line bg-panel2 px-2 font-mono text-[12px] text-ink outline-none focus:border-accent"
                placeholder="{artist? - }{title}"
                spellcheck="false"
              />
            </label>
            <p class="text-[11px] leading-relaxed text-mute">{{ t('library.tplHelp') }}</p>
          </div>

          <div class="min-h-0 flex-1 overflow-auto px-4 py-3">
            <div class="mb-2 flex items-center justify-between text-[11px] text-mute">
              <span>{{ t('library.preview') }}</span>
              <span v-if="previewing">{{ t('library.previewing') }}</span>
              <span v-else>{{ t('library.willChange', { n: pendingRows.length }) }}</span>
            </div>
            <ul v-if="previewRows.length" class="space-y-1.5">
              <li v-for="r in previewRows" :key="r.path" class="rounded-lg bg-panel2 px-2.5 py-2 text-[11px]">
                <template v-if="r.renamed">
                  <div class="truncate text-mute line-through" :title="r.oldName">{{ r.oldName }}</div>
                  <div class="truncate font-mono text-ink" :title="r.newName">→ {{ r.newName }}</div>
                </template>
                <div v-else class="truncate text-mute" :title="r.oldName">{{ r.oldName }}</div>
                <div v-if="r.changed" class="mt-0.5 truncate text-accent" :title="tagSummary(r)">{{ tagSummary(r) }}</div>
                <div v-if="r.conflict" class="mt-0.5 text-danger">{{ t('library.conflictNote') }}</div>
                <div v-if="!r.changed && !r.renamed" class="mt-0.5 text-mute">{{ t('library.noChange') }}</div>
              </li>
            </ul>
            <p v-else-if="!previewing" class="text-[11px] text-mute">{{ t('library.previewHint') }}</p>
          </div>

          <div class="flex items-center gap-3 border-t border-line px-4 py-3">
            <button
              class="h-8 flex-1 rounded-lg bg-accent text-[12px] font-medium text-white transition-opacity hover:opacity-90 disabled:opacity-40"
              :disabled="applying || previewing || !pendingRows.length"
              @click="apply"
            >
              {{ applying ? t('library.applying') : t('library.apply', { n: pendingRows.length }) }}
            </button>
          </div>
        </aside>
      </div>
    </div>
  </ViewShell>
</template>
