import { reactive } from 'vue'

export interface QueueItem {
  id: number
  url: string
  status: 'pending'
}

const state = reactive<{ items: QueueItem[] }>({ items: [] })
let nextId = 1

export function useQueue() {
  return state
}

// enqueue 把解析得到的标准链接放入下载队列，已存在的地址自动跳过；返回实际加入的数量。
export function enqueue(urls: string[]): number {
  let added = 0
  for (const url of urls) {
    if (!url || state.items.some((item) => item.url === url)) continue
    state.items.push({ id: nextId++, url, status: 'pending' })
    added++
  }
  return added
}

export function removeFromQueue(id: number) {
  const i = state.items.findIndex((item) => item.id === id)
  if (i >= 0) state.items.splice(i, 1)
}
