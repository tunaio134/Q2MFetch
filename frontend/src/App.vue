<script setup lang="ts">
import { onMounted, ref } from 'vue'
import NavIcon from './components/NavIcon.vue'
import ParseView from './views/ParseView.vue'
import DownloadView from './views/DownloadView.vue'
import LibraryView from './views/LibraryView.vue'
import RulesView from './views/RulesView.vue'
import SettingsView from './views/SettingsView.vue'
import { AppService } from '../bindings/github.com/tunaio134/Q2MFetch'
import { t, type MessageKey } from './lib/i18n'

type ViewId = 'parse' | 'download' | 'library' | 'rules' | 'settings'

const navItems: { id: ViewId; labelKey: MessageKey }[] = [
  { id: 'parse', labelKey: 'nav.parse' },
  { id: 'download', labelKey: 'nav.download' },
  { id: 'library', labelKey: 'nav.library' },
  { id: 'rules', labelKey: 'nav.rules' },
]

const views: Record<ViewId, unknown> = {
  parse: ParseView,
  download: DownloadView,
  library: LibraryView,
  rules: RulesView,
  settings: SettingsView,
}

const active = ref<ViewId>('parse')
const version = ref('')

onMounted(async () => {
  try {
    version.value = await AppService.Version()
  } catch {
    version.value = ''
  }
})
</script>

<template>
  <div class="flex h-full bg-bg text-ink">
    <aside class="flex w-[212px] shrink-0 flex-col border-r border-line bg-panel">
      <div class="flex items-center gap-2.5 px-5 pb-5 pt-6">
        <div class="grid h-7 w-7 place-items-center rounded-lg bg-accent text-[13px] font-semibold text-white">
          Q
        </div>
        <div>
          <div class="text-[14px] font-medium leading-tight">Q2MFetch</div>
          <div class="mt-0.5 text-[11px] leading-tight text-mute">{{ t('app.subtitle') }}</div>
        </div>
      </div>

      <nav class="flex flex-col gap-1 px-3">
        <button
          v-for="item in navItems"
          :key="item.id"
          class="flex h-9 w-full items-center gap-2.5 rounded-lg px-3 text-left text-[13px] transition-colors"
          :class="
            active === item.id
              ? 'bg-accent-soft font-medium text-accent'
              : 'text-mute hover:bg-panel2 hover:text-ink'
          "
          @click="active = item.id"
        >
          <NavIcon :name="item.id" class="h-4 w-4 shrink-0" />
          <span>{{ t(item.labelKey) }}</span>
        </button>
      </nav>

      <div class="mt-auto flex items-center justify-between px-3 pb-4">
        <button
          class="grid h-9 w-9 place-items-center rounded-lg transition-colors"
          :class="
            active === 'settings'
              ? 'bg-accent-soft text-accent'
              : 'text-mute hover:bg-panel2 hover:text-ink'
          "
          :title="t('nav.settings')"
          :aria-label="t('nav.settings')"
          @click="active = 'settings'"
        >
          <NavIcon name="settings" class="h-[18px] w-[18px]" />
        </button>
        <span class="pr-2 text-[11px] text-mute">v{{ version || '0.1.0' }}</span>
      </div>
    </aside>

    <main class="min-w-0 flex-1 overflow-auto">
      <KeepAlive>
        <component :is="views[active]" @sent="active = 'download'" />
      </KeepAlive>
    </main>
  </div>
</template>
