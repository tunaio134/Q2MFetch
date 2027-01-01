<script setup lang="ts">
import { onMounted, ref } from 'vue'
import ViewShell from '../components/ViewShell.vue'
import { AppService, SettingsService } from '../../bindings/github.com/tunaio134/Q2MFetch'
import type { Tool } from '../../bindings/github.com/tunaio134/Q2MFetch/internal/tools/models'
import type { Cookie } from '../../bindings/github.com/tunaio134/Q2MFetch/internal/config/models'
import { getTheme, setTheme, type ThemeMode } from '../lib/theme'
import { getLocaleMode, localeList, setLocaleMode, t, type LocaleMode, type MessageKey } from '../lib/i18n'

type SectionId = 'appearance' | 'cookie' | 'tools' | 'about'

const sections: { id: SectionId; labelKey: MessageKey }[] = [
  { id: 'appearance', labelKey: 'settings.nav.appearance' },
  { id: 'cookie', labelKey: 'settings.nav.cookie' },
  { id: 'tools', labelKey: 'settings.nav.tools' },
  { id: 'about', labelKey: 'settings.nav.about' },
]
const section = ref<SectionId>('appearance')

const themeMode = ref<ThemeMode>(getTheme())
const themeOptions: { value: ThemeMode; labelKey: MessageKey }[] = [
  { value: 'system', labelKey: 'settings.theme.system' },
  { value: 'light', labelKey: 'settings.theme.light' },
  { value: 'dark', labelKey: 'settings.theme.dark' },
]
const futureAppearance: { titleKey: MessageKey; descKey: MessageKey }[] = [
  { titleKey: 'settings.appearance.color', descKey: 'settings.appearance.colorDesc' },
  { titleKey: 'settings.appearance.bg', descKey: 'settings.appearance.bgDesc' },
]
function chooseTheme(mode: ThemeMode) {
  themeMode.value = mode
  setTheme(mode)
}

const localeMode = ref<LocaleMode>(getLocaleMode())
const languageOptions: { value: LocaleMode; labelKey: MessageKey }[] = [
  { value: 'system', labelKey: 'settings.language.mode.system' },
  ...localeList.map((l) => ({
    value: l.value as LocaleMode,
    labelKey: `settings.language.mode.${l.value}` as MessageKey,
  })),
]
function chooseLocale(mode: LocaleMode) {
  localeMode.value = mode
  setLocaleMode(mode)
}

const cookie = ref<Cookie>({ mode: 'none', browser: 'edge', file: '' })
const cookieError = ref('')
const browsers = [
  { value: 'edge', label: 'Microsoft Edge' },
  { value: 'chrome', label: 'Google Chrome' },
  { value: 'firefox', label: 'Mozilla Firefox' },
  { value: 'brave', label: 'Brave' },
  { value: 'chromium', label: 'Chromium' },
]

function errMsg(e: unknown) {
  return e instanceof Error ? e.message : String(e)
}

async function loadCookie() {
  try {
    cookie.value = await SettingsService.CookieOptions()
  } catch (e) {
    cookieError.value = errMsg(e)
  }
}

async function chooseCookieMode(mode: string) {
  cookieError.value = ''
  try {
    if (mode === 'file') {
      cookie.value = await SettingsService.PickCookieFile()
      return
    }
    cookie.value = await SettingsService.SetCookie({
      mode,
      browser: cookie.value.browser || 'edge',
      file: '',
    })
  } catch (e) {
    cookieError.value = errMsg(e)
    await loadCookie()
  }
}

async function changeBrowser(event: Event) {
  const browser = (event.target as HTMLSelectElement).value
  cookieError.value = ''
  try {
    cookie.value = await SettingsService.SetCookie({ mode: 'browser', browser, file: '' })
  } catch (e) {
    cookieError.value = errMsg(e)
    await loadCookie()
  }
}

async function pickCookieFile() {
  cookieError.value = ''
  try {
    cookie.value = await SettingsService.PickCookieFile()
  } catch (e) {
    cookieError.value = errMsg(e)
  }
}

const tools = ref<Tool[]>([])
const busy = ref(false)
const error = ref('')
const version = ref('')

const titles: Record<string, string> = {
  'yt-dlp': 'yt-dlp',
  ffmpeg: 'ffmpeg',
}

function candidates(tool: Tool) {
  return tool.candidates ?? []
}

function selectedCandidate(tool: Tool) {
  return candidates(tool).find((c) => c.path === tool.selected) ?? null
}

async function run(task: () => Promise<Tool[] | null>) {
  busy.value = true
  error.value = ''
  try {
    const result = await task()
    if (result) tools.value = result
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  } finally {
    busy.value = false
  }
}

function refresh() {
  return run(() => SettingsService.DetectTools())
}

function onSelect(tool: Tool, event: Event) {
  const path = (event.target as HTMLSelectElement).value
  if (!path || path === tool.selected) return
  return run(() => SettingsService.SelectTool(tool.name, path))
}

function onPick(name: string) {
  return run(() => SettingsService.PickTool(name))
}

onMounted(async () => {
  refresh()
  loadCookie()
  try {
    version.value = await AppService.Version()
  } catch {
    version.value = ''
  }
})
</script>

<template>
  <ViewShell :title="t('settings.title')" :desc="t('settings.desc')">
    <div class="flex min-h-0 flex-1 gap-6">
      <nav class="flex w-[132px] shrink-0 flex-col gap-0.5">
        <button
          v-for="s in sections"
          :key="s.id"
          class="h-8 rounded-lg px-3 text-left text-[13px] transition-colors"
          :class="
            section === s.id
              ? 'bg-accent-soft font-medium text-accent'
              : 'text-mute hover:bg-panel2 hover:text-ink'
          "
          @click="section = s.id"
        >
          {{ t(s.labelKey) }}
        </button>
      </nav>

      <div class="min-h-0 min-w-0 flex-1 overflow-auto">
        <!-- 外观 -->
        <section v-if="section === 'appearance'" class="rounded-xl border border-line bg-panel">
          <header class="border-b border-line px-5 py-4">
            <h2 class="text-[14px] font-medium">{{ t('settings.appearance.title') }}</h2>
            <p class="mt-0.5 text-[12px] text-mute">{{ t('settings.appearance.desc') }}</p>
          </header>

          <div class="divide-y divide-line">
            <div class="flex items-center justify-between gap-4 px-5 py-4">
              <div>
                <div class="text-[13px]">{{ t('settings.appearance.mode') }}</div>
                <div class="mt-0.5 text-[12px] text-mute">{{ t('settings.appearance.modeDesc') }}</div>
              </div>
              <div class="flex shrink-0 rounded-lg border border-line bg-panel2 p-0.5">
                <button
                  v-for="opt in themeOptions"
                  :key="opt.value"
                  class="h-7 rounded-md px-3 text-[12px] transition-colors"
                  :class="
                    themeMode === opt.value
                      ? 'bg-panel font-medium text-accent'
                      : 'text-mute hover:text-ink'
                  "
                  @click="chooseTheme(opt.value)"
                >
                  {{ t(opt.labelKey) }}
                </button>
              </div>
            </div>

            <div class="flex items-center justify-between gap-4 px-5 py-4">
              <div>
                <div class="text-[13px]">{{ t('settings.language.label') }}</div>
                <div class="mt-0.5 text-[12px] text-mute">{{ t('settings.language.desc') }}</div>
              </div>
              <div class="flex shrink-0 rounded-lg border border-line bg-panel2 p-0.5">
                <button
                  v-for="opt in languageOptions"
                  :key="opt.value"
                  class="h-7 rounded-md px-3 text-[12px] transition-colors"
                  :class="
                    localeMode === opt.value
                      ? 'bg-panel font-medium text-accent'
                      : 'text-mute hover:text-ink'
                  "
                  @click="chooseLocale(opt.value)"
                >
                  {{ t(opt.labelKey) }}
                </button>
              </div>
            </div>

            <div
              v-for="future in futureAppearance"
              :key="future.titleKey"
              class="flex items-center justify-between gap-4 px-5 py-4"
            >
              <div>
                <div class="flex items-center gap-2 text-[13px] text-mute">
                  <span>{{ t(future.titleKey) }}</span>
                  <span class="rounded-full bg-panel2 px-2 py-0.5 text-[11px]">{{ t('settings.appearance.futureBadge') }}</span>
                </div>
                <div class="mt-0.5 text-[12px] text-mute">{{ t(future.descKey) }}</div>
              </div>
            </div>
          </div>
        </section>

        <!-- B 站登录 -->
        <section v-else-if="section === 'cookie'" class="rounded-xl border border-line bg-panel">
          <header class="border-b border-line px-5 py-4">
            <h2 class="text-[14px] font-medium">{{ t('settings.cookie.title') }}</h2>
            <p class="mt-0.5 text-[12px] text-mute">
              {{ t('settings.cookie.desc') }}
            </p>
          </header>

          <div class="divide-y divide-line">
            <label class="flex cursor-pointer items-start gap-3 px-5 py-4">
              <input
                type="radio"
                name="cookie-mode"
                class="mt-0.5"
                style="accent-color: var(--accent)"
                :checked="cookie.mode === 'none'"
                @change="chooseCookieMode('none')"
              />
              <div>
                <div class="text-[13px]">{{ t('settings.cookie.none') }}</div>
                <div class="mt-0.5 text-[12px] text-mute">{{ t('settings.cookie.noneDesc') }}</div>
              </div>
            </label>

            <div class="px-5 py-4">
              <label class="flex cursor-pointer items-start gap-3">
                <input
                  type="radio"
                  name="cookie-mode"
                  class="mt-0.5"
                  style="accent-color: var(--accent)"
                  :checked="cookie.mode === 'browser'"
                  @change="chooseCookieMode('browser')"
                />
                <div>
                  <div class="text-[13px]">{{ t('settings.cookie.browser') }}</div>
                  <div class="mt-0.5 text-[12px] text-mute">{{ t('settings.cookie.browserDesc') }}</div>
                </div>
              </label>
              <div v-if="cookie.mode === 'browser'" class="mt-3 flex flex-wrap items-center gap-2 pl-6">
                <span class="text-[12px] text-mute">{{ t('settings.cookie.browserLabel') }}</span>
                <select
                  class="h-8 rounded-lg border border-line bg-panel2 px-2 text-[12px] text-ink outline-none focus:border-accent"
                  :value="cookie.browser"
                  @change="changeBrowser"
                >
                  <option v-for="b in browsers" :key="b.value" :value="b.value">{{ b.label }}</option>
                </select>
                <span class="text-[11px] text-mute">{{ t('settings.cookie.browserNote') }}</span>
              </div>
            </div>

            <div class="px-5 py-4">
              <label class="flex cursor-pointer items-start gap-3">
                <input
                  type="radio"
                  name="cookie-mode"
                  class="mt-0.5"
                  style="accent-color: var(--accent)"
                  :checked="cookie.mode === 'file'"
                  @change="chooseCookieMode('file')"
                />
                <div>
                  <div class="text-[13px]">{{ t('settings.cookie.file') }}</div>
                  <div class="mt-0.5 text-[12px] text-mute">{{ t('settings.cookie.fileDesc') }}</div>
                </div>
              </label>
              <div v-if="cookie.mode === 'file'" class="mt-3 flex items-center gap-2 pl-6">
                <span class="min-w-0 flex-1 truncate font-mono text-[12px]" :title="cookie.file">{{ cookie.file }}</span>
                <button
                  class="h-8 shrink-0 rounded-lg border border-line px-3 text-[12px] transition-colors hover:bg-panel2"
                  @click="pickCookieFile"
                >
                  {{ t('settings.cookie.reselect') }}
                </button>
              </div>
            </div>
          </div>

          <p v-if="cookieError" class="mx-5 my-4 rounded-lg bg-danger-soft px-3 py-2 text-[12px] text-danger">
            {{ cookieError }}
          </p>
        </section>

        <!-- 外部工具 -->
        <section v-else-if="section === 'tools'" class="rounded-xl border border-line bg-panel">
          <header class="flex items-start justify-between gap-4 border-b border-line px-5 py-4">
            <div>
              <h2 class="text-[14px] font-medium">{{ t('settings.tools.title') }}</h2>
              <p class="mt-0.5 text-[12px] text-mute">
                {{ t('settings.tools.desc') }}
              </p>
            </div>
            <button
              class="h-8 shrink-0 rounded-lg border border-line px-3 text-[12px] transition-colors hover:bg-panel2 disabled:opacity-50"
              :disabled="busy"
              @click="refresh"
            >
              {{ t('settings.tools.redetect') }}
            </button>
          </header>

          <p v-if="error" class="mx-5 mt-4 rounded-lg bg-danger-soft px-3 py-2 text-[12px] text-danger">
            {{ error }}
          </p>

          <ul class="divide-y divide-line">
            <li v-for="tool in tools" :key="tool.name" class="px-5 py-4">
              <div class="flex items-center gap-2.5">
                <span class="font-mono text-[13px] font-medium">{{ titles[tool.name] ?? tool.name }}</span>
                <span
                  v-if="tool.selected"
                  class="rounded-full bg-ok-soft px-2 py-0.5 text-[11px] text-ok"
                >
                  {{ t('settings.tools.ready') }}
                </span>
                <span
                  v-else
                  class="rounded-full bg-danger-soft px-2 py-0.5 text-[11px] text-danger"
                >
                  {{ t('settings.tools.missing') }}
                </span>
                <span v-if="tool.selected" class="ml-auto font-mono text-[12px] text-mute">
                  {{ selectedCandidate(tool)?.version }}
                </span>
              </div>

              <div class="mt-2.5 flex items-center gap-2">
                <select
                  v-if="candidates(tool).length > 0"
                  class="h-9 min-w-0 flex-1 rounded-lg border border-line bg-panel2 px-2.5 font-mono text-[12px] text-ink outline-none focus:border-accent"
                  :value="tool.selected"
                  :disabled="busy"
                  @change="onSelect(tool, $event)"
                >
                  <option v-for="c in candidates(tool)" :key="c.path" :value="c.path">
                    {{ c.path }}（{{ c.source }} · {{ c.version }}）
                  </option>
                </select>
                <span v-else class="flex-1 text-[12px] text-mute">
                  {{ t('settings.tools.notFoundHint') }}
                </span>
                <button
                  class="h-9 shrink-0 rounded-lg border border-line px-3 text-[12px] transition-colors hover:bg-panel2 disabled:opacity-50"
                  :disabled="busy"
                  @click="onPick(tool.name)"
                >
                  {{ t('settings.tools.pick') }}
                </button>
              </div>
            </li>
          </ul>

          <p v-if="!tools.length && !busy" class="px-5 py-6 text-center text-[12px] text-mute">
            {{ t('settings.tools.detecting') }}
          </p>
        </section>

        <!-- 关于 -->
        <section v-else class="rounded-xl border border-line bg-panel">
          <header class="border-b border-line px-5 py-4">
            <h2 class="text-[14px] font-medium">{{ t('settings.about.title') }}</h2>
            <p class="mt-0.5 text-[12px] text-mute">{{ t('settings.about.desc') }}</p>
          </header>
          <dl class="divide-y divide-line text-[13px]">
            <div class="flex items-center justify-between px-5 py-3.5">
              <dt class="text-mute">{{ t('settings.about.version') }}</dt>
              <dd class="font-mono text-[12px]">v{{ version || '0.1.0' }}</dd>
            </div>
            <div class="flex items-center justify-between px-5 py-3.5">
              <dt class="text-mute">{{ t('settings.about.stack') }}</dt>
              <dd class="font-mono text-[12px]">Wails v3 · Vue 3 · Go</dd>
            </div>
          </dl>
        </section>
      </div>
    </div>
  </ViewShell>
</template>
