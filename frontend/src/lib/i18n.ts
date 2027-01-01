import { computed, ref, watch } from 'vue'
import zhCN from '../locales/zh-CN'
import enUS from '../locales/en-US'

export type MessageKey = keyof typeof zhCN

const dicts = { 'zh-CN': zhCN, 'en-US': enUS } as const
export type Locale = keyof typeof dicts
export type LocaleMode = 'system' | Locale

export const localeList: { value: Locale; label: string }[] = [
  { value: 'zh-CN', label: '简体中文' },
  { value: 'en-US', label: 'English' },
]

const STORAGE_KEY = 'q2m.locale'

function loadMode(): LocaleMode {
  const saved = localStorage.getItem(STORAGE_KEY)
  if (saved === 'zh-CN' || saved === 'en-US') return saved
  return 'system'
}

const mode = ref<LocaleMode>(loadMode())

function systemLocale(): Locale {
  const langs = navigator.languages?.length ? navigator.languages : [navigator.language]
  return langs.some((l) => l.toLowerCase().startsWith('zh')) ? 'zh-CN' : 'en-US'
}

export const locale = computed<Locale>(() => (mode.value === 'system' ? systemLocale() : mode.value))

/** 当前的语言选择（可能是「跟随系统」）。 */
export function getLocaleMode(): LocaleMode {
  return mode.value
}

/** 切换界面语言，立即生效并记住选择。 */
export function setLocaleMode(next: LocaleMode) {
  mode.value = next
  localStorage.setItem(STORAGE_KEY, next)
  document.documentElement.lang = locale.value
}

// 语言变化时同步 <html lang>，方便浏览器处理字体与断词。
watch(locale, (v) => (document.documentElement.lang = v), { immediate: true })

/** 取文案；key 不在当前语言里时回落到简体中文，再没有就原样返回 key。 */
export function t(key: MessageKey, params?: Record<string, string | number>): string {
  const dict = dicts[locale.value] as Record<string, string>
  let text = dict[key] ?? (zhCN as Record<string, string>)[key] ?? key
  if (params) {
    for (const [k, v] of Object.entries(params)) {
      text = text.replaceAll(`{${k}}`, String(v))
    }
  }
  return text
}
