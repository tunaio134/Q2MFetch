<script setup lang="ts">
import { onMounted, ref } from 'vue'
import ViewShell from '../components/ViewShell.vue'
import { AppService, SettingsService } from '../../bindings/github.com/tunaio134/Q2MFetch'
import type { Tool } from '../../bindings/github.com/tunaio134/Q2MFetch/internal/tools/models'
import type { Cookie } from '../../bindings/github.com/tunaio134/Q2MFetch/internal/config/models'
import { getTheme, setTheme, type ThemeMode } from '../lib/theme'

type SectionId = 'appearance' | 'cookie' | 'tools' | 'about'

const sections: { id: SectionId; label: string }[] = [
  { id: 'appearance', label: '外观' },
  { id: 'cookie', label: 'B 站登录' },
  { id: 'tools', label: '外部工具' },
  { id: 'about', label: '关于' },
]
const section = ref<SectionId>('appearance')

const themeMode = ref<ThemeMode>(getTheme())
const themeOptions: { value: ThemeMode; label: string }[] = [
  { value: 'system', label: '跟随系统' },
  { value: 'light', label: '浅色' },
  { value: 'dark', label: '深色' },
]
const futureAppearance = [
  { title: '主题色', desc: '自选强调色，替换当前固定的蓝色' },
  { title: '背景图', desc: '自定义窗口背景图与透明度' },
]
function chooseTheme(mode: ThemeMode) {
  themeMode.value = mode
  setTheme(mode)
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
  <ViewShell title="设置" desc="外观、B 站登录、外部工具与版本信息。">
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
          {{ s.label }}
        </button>
      </nav>

      <div class="min-h-0 min-w-0 flex-1 overflow-auto">
        <!-- 外观 -->
        <section v-if="section === 'appearance'" class="rounded-xl border border-line bg-panel">
          <header class="border-b border-line px-5 py-4">
            <h2 class="text-[14px] font-medium">主题</h2>
            <p class="mt-0.5 text-[12px] text-mute">先支持深浅色切换，主题色与背景图后续补上。</p>
          </header>

          <div class="divide-y divide-line">
            <div class="flex items-center justify-between gap-4 px-5 py-4">
              <div>
                <div class="text-[13px]">配色模式</div>
                <div class="mt-0.5 text-[12px] text-mute">跟随系统时随系统深浅色自动切换</div>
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
                  {{ opt.label }}
                </button>
              </div>
            </div>

            <div
              v-for="future in futureAppearance"
              :key="future.title"
              class="flex items-center justify-between gap-4 px-5 py-4"
            >
              <div>
                <div class="flex items-center gap-2 text-[13px] text-mute">
                  <span>{{ future.title }}</span>
                  <span class="rounded-full bg-panel2 px-2 py-0.5 text-[11px]">即将支持</span>
                </div>
                <div class="mt-0.5 text-[12px] text-mute">{{ future.desc }}</div>
              </div>
            </div>
          </div>
        </section>

        <!-- B 站登录 -->
        <section v-else-if="section === 'cookie'" class="rounded-xl border border-line bg-panel">
          <header class="border-b border-line px-5 py-4">
            <h2 class="text-[14px] font-medium">B 站登录</h2>
            <p class="mt-0.5 text-[12px] text-mute">
              收藏夹、稍后再看与 1080p 以上清晰度需要登录信息；cookie 只保存在本机，解析和下载时由 yt-dlp 使用。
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
                <div class="text-[13px]">不使用登录</div>
                <div class="mt-0.5 text-[12px] text-mute">匿名访问，公开视频与合集不受影响</div>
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
                  <div class="text-[13px]">从浏览器读取 cookie</div>
                  <div class="mt-0.5 text-[12px] text-mute">读取本机浏览器中已登录的 B 站账号</div>
                </div>
              </label>
              <div v-if="cookie.mode === 'browser'" class="mt-3 flex flex-wrap items-center gap-2 pl-6">
                <span class="text-[12px] text-mute">浏览器</span>
                <select
                  class="h-8 rounded-lg border border-line bg-panel2 px-2 text-[12px] text-ink outline-none focus:border-accent"
                  :value="cookie.browser"
                  @change="changeBrowser"
                >
                  <option v-for="b in browsers" :key="b.value" :value="b.value">{{ b.label }}</option>
                </select>
                <span class="text-[11px] text-mute">Chrome / Edge 新版可能提示无法解密，此时请改用 cookies.txt</span>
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
                  <div class="text-[13px]">使用 cookies.txt 文件</div>
                  <div class="mt-0.5 text-[12px] text-mute">浏览器扩展导出的 Netscape 格式 cookie 文件</div>
                </div>
              </label>
              <div v-if="cookie.mode === 'file'" class="mt-3 flex items-center gap-2 pl-6">
                <span class="min-w-0 flex-1 truncate font-mono text-[12px]" :title="cookie.file">{{ cookie.file }}</span>
                <button
                  class="h-8 shrink-0 rounded-lg border border-line px-3 text-[12px] transition-colors hover:bg-panel2"
                  @click="pickCookieFile"
                >
                  重新选择…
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
              <h2 class="text-[14px] font-medium">外部工具</h2>
              <p class="mt-0.5 text-[12px] text-mute">
                自动扫描 PATH 与常见安装目录；也可以手动指定可执行文件。
              </p>
            </div>
            <button
              class="h-8 shrink-0 rounded-lg border border-line px-3 text-[12px] transition-colors hover:bg-panel2 disabled:opacity-50"
              :disabled="busy"
              @click="refresh"
            >
              重新检测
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
                  已就绪
                </span>
                <span
                  v-else
                  class="rounded-full bg-danger-soft px-2 py-0.5 text-[11px] text-danger"
                >
                  未找到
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
                  PATH 与常见目录里都没找到，请手动选择可执行文件。
                </span>
                <button
                  class="h-9 shrink-0 rounded-lg border border-line px-3 text-[12px] transition-colors hover:bg-panel2 disabled:opacity-50"
                  :disabled="busy"
                  @click="onPick(tool.name)"
                >
                  选择文件…
                </button>
              </div>
            </li>
          </ul>

          <p v-if="!tools.length && !busy" class="px-5 py-6 text-center text-[12px] text-mute">
            正在检测…
          </p>
        </section>

        <!-- 关于 -->
        <section v-else class="rounded-xl border border-line bg-panel">
          <header class="border-b border-line px-5 py-4">
            <h2 class="text-[14px] font-medium">关于 Q2MFetch</h2>
            <p class="mt-0.5 text-[12px] text-mute">B 站下载与本地音乐库管理工具。</p>
          </header>
          <dl class="divide-y divide-line text-[13px]">
            <div class="flex items-center justify-between px-5 py-3.5">
              <dt class="text-mute">版本</dt>
              <dd class="font-mono text-[12px]">v{{ version || '0.1.0' }}</dd>
            </div>
            <div class="flex items-center justify-between px-5 py-3.5">
              <dt class="text-mute">技术栈</dt>
              <dd class="font-mono text-[12px]">Wails v3 · Vue 3 · Go</dd>
            </div>
          </dl>
        </section>
      </div>
    </div>
  </ViewShell>
</template>
