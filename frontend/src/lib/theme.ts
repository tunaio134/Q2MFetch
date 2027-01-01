export type ThemeMode = 'system' | 'light' | 'dark'

const STORAGE_KEY = 'q2m.theme'
const media = window.matchMedia('(prefers-color-scheme: dark)')

function resolve(mode: ThemeMode): 'light' | 'dark' {
  if (mode === 'system') return media.matches ? 'dark' : 'light'
  return mode
}

function apply(mode: ThemeMode) {
  document.documentElement.dataset.theme = resolve(mode)
}

export function getTheme(): ThemeMode {
  const saved = localStorage.getItem(STORAGE_KEY)
  return saved === 'light' || saved === 'dark' ? saved : 'system'
}

export function setTheme(mode: ThemeMode) {
  localStorage.setItem(STORAGE_KEY, mode)
  apply(mode)
}

export function initTheme() {
  apply(getTheme())
  // 跟随系统时，系统主题变了要跟着变
  media.addEventListener('change', () => {
    if (getTheme() === 'system') apply('system')
  })
}

export const themeLabels: Record<ThemeMode, string> = {
  system: '跟随系统',
  light: '浅色',
  dark: '深色',
}
