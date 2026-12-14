<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, reactive, ref, shallowRef, watch } from 'vue'
import { Clipboard, Events } from '@wailsio/runtime'
import { COSService } from '../bindings/cosp-desktop'
import type { $Object, Settings } from '../bindings/cosp-desktop/internal/cosstore/models'
import Icon from './components/Icon.vue'

const config = ref<Settings>()
const booting = ref(true)
const listing = ref(false)
const busy = ref('')
const listError = ref('')
const notice = ref<{ text: string; error: boolean }>()
let noticeTimer: ReturnType<typeof setTimeout> | undefined
let stopTrayListener: (() => void) | undefined

const pageSize = 50
const allObjects = shallowRef<$Object[]>([])
const page = ref(0)
const lastPage = computed(() => Math.max(0, Math.ceil(allObjects.value.length / pageSize) - 1))
const objects = computed(() => {
  const start = page.value * pageSize
  return allObjects.value.slice(start, start + pageSize)
})
const searchInput = ref<HTMLInputElement>()
const tableScroll = ref<HTMLDivElement>()
const prefixInput = ref('')
const prefix = ref('')
const selected = ref<$Object>()
const previewURL = ref('')
const previewLoading = ref(false)
const previewError = ref('')
const dimensions = ref('')
const imageDialog = ref<HTMLDialogElement>()
const originalSize = ref(false)

const settingsDialog = ref<HTMLDialogElement>()
const settingsForm = reactive({ bucket: '', region: '', secretId: '', secretKey: '' })
const settingsError = ref('')
const deleteDialog = ref<HTMLDialogElement>()
const deleteKey = ref('')
const deleteError = ref('')
const ready = computed(() => Boolean(config.value?.hasSecret))
const locked = computed(() => booting.value || listing.value || busy.value !== '')
const trayRefreshPending = ref(false)

// macOS uses Cmd for its shortcuts. On Windows, Alt keeps Ctrl+F and Ctrl+C free for their usual meaning.
const isMac = /Mac/i.test(navigator.userAgent)
const shortcuts = isMac
  ? { paste: '⌘V', search: '⌘F', copy: '⌘C', searchKeys: 'Meta+F' }
  : { paste: 'Ctrl+V', search: 'Alt+F', copy: 'Alt+C', searchKeys: 'Alt+F' }

const dateFormat = new Intl.DateTimeFormat('zh-CN', {
  year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false,
})

function formatDate(value: string) {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? '—' : dateFormat.format(date)
}

function formatBytes(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  const power = Math.min(3, Math.floor(Math.log(bytes) / Math.log(1024)))
  return `${(bytes / 1024 ** power).toFixed(1)} ${['B', 'KiB', 'MiB', 'GiB'][power]}`
}

function message(error: unknown) {
  return error instanceof Error ? error.message : String(error)
}

function flash(text: string, error = false) {
  clearTimeout(noticeTimer)
  notice.value = { text, error }
  if (!error) noticeTimer = setTimeout(() => { notice.value = undefined }, 5000)
}

async function loadObjects(filter: string, index = 0) {
  listing.value = true
  listError.value = ''
  try {
    allObjects.value = (await COSService.List(filter)) ?? []
    page.value = Math.min(index, lastPage.value)
    prefix.value = filter
  } catch (error) {
    listError.value = message(error)
  } finally {
    listing.value = false
  }
}

function search() {
  if (locked.value || !ready.value) return
  selected.value = undefined
  return loadObjects(prefixInput.value)
}

function changePage(direction: -1 | 1) {
  if (locked.value) return
  const target = page.value + direction
  if (target >= 0 && target <= lastPage.value) page.value = target
}

function reload() {
  return loadObjects(prefix.value)
}

function openSettings() {
  Object.assign(settingsForm, {
    bucket: config.value?.bucket ?? '', region: config.value?.region ?? '',
    secretId: config.value?.secretId ?? '', secretKey: '',
  })
  settingsError.value = ''
  settingsDialog.value?.showModal()
}

async function saveSettings() {
  if (busy.value) return
  settingsError.value = ''
  busy.value = '保存设置'
  try {
    config.value = await COSService.SaveSettings({ ...settingsForm })
    settingsDialog.value?.close()
    selected.value = undefined
    allObjects.value = []
    page.value = 0
    prefix.value = ''
    prefixInput.value = ''
    await reload()
    if (!listError.value) flash('连接设置已保存')
  } catch (error) {
    settingsError.value = message(error)
  } finally {
    busy.value = ''
  }
}

async function upload(fromClipboard: boolean) {
  if (locked.value || !ready.value) return
  busy.value = fromClipboard ? '正在上传剪贴板图片' : '正在选择或上传图片'
  try {
    const { object, copied } = fromClipboard
      ? await COSService.UploadClipboard()
      : { object: await COSService.UploadFile(), copied: false }
    if (!object) return
    selected.value = object
    const linkStatus = copied ? '，链接已复制' : '，链接复制失败'
    flash(`已上传 ${object.key}${fromClipboard ? linkStatus : ''}`, fromClipboard && !copied)
    await reload()
  } catch (error) {
    flash(message(error), true)
  } finally {
    busy.value = ''
  }
}

function openDelete(key = '') {
  deleteKey.value = key
  deleteError.value = ''
  deleteDialog.value?.showModal()
}

async function confirmDelete() {
  if (locked.value || !deleteKey.value) return
  const key = deleteKey.value
  deleteError.value = ''
  busy.value = '正在删除对象'
  try {
    await COSService.Delete(key)
    deleteDialog.value?.close()
    if (selected.value?.key === key) selected.value = undefined
    allObjects.value = allObjects.value.filter(object => object.key !== key)
    page.value = Math.min(page.value, lastPage.value)
    flash(`删除请求已完成 · ${key}`)
    await loadObjects(prefix.value, page.value)
  } catch (error) {
    deleteError.value = message(error)
  } finally {
    busy.value = ''
  }
}

async function copyAddress() {
  if (!selected.value) return
  try {
    await Clipboard.SetText(selected.value.url)
    flash('已复制对象链接')
  } catch (error) {
    flash(message(error), true)
  }
}

const textEntry = 'input, textarea, select, [contenteditable="true"]'

// Select the previous or next object, moving across pages when the selection reaches an edge.
function selectByOffset(offset: -1 | 1) {
  const all = allObjects.value
  const current = selected.value ? all.findIndex(object => object.key === selected.value?.key) : -1
  const target = current < 0 ? page.value * pageSize : Math.min(all.length - 1, Math.max(0, current + offset))
  selected.value = all[target]
  page.value = Math.floor(target / pageSize)
  void nextTick(() => tableScroll.value?.querySelector('.selected-row')?.scrollIntoView({ block: 'nearest' }))
}

// Enter keeps its normal meaning in form fields and on buttons, except on the object that is already selected.
function enterOpensImage(target: Element | null) {
  if (target?.closest(textEntry)) return false
  const control = target?.closest('button, a, summary')
  return !control || control.matches('.object-button[aria-pressed="true"]')
}

// On macOS Cmd+C should still copy selected text, so only take it over when no text is selected.
function hasTextSelection() {
  const field = document.activeElement
  if (field instanceof HTMLInputElement || field instanceof HTMLTextAreaElement) {
    if (field.selectionStart !== field.selectionEnd) return true
  }
  return Boolean(window.getSelection()?.toString())
}

function isLetter(event: KeyboardEvent, letter: string) {
  return event.key.toLowerCase() === letter || event.code === `Key${letter.toUpperCase()}`
}

function handleShortcut(event: KeyboardEvent) {
  if (event.isComposing || !ready.value || document.querySelector('dialog[open]')) return
  const target = event.target instanceof Element ? event.target : null
  const unmodified = !event.altKey && !event.ctrlKey && !event.metaKey && !event.shiftKey

  if (unmodified && (event.key === 'ArrowUp' || event.key === 'ArrowDown')) {
    // Holding the key keeps moving. The search box has no use for the vertical arrow keys.
    if (!allObjects.value.length || (target?.closest(textEntry) && target !== searchInput.value)) return
    event.preventDefault()
    selectByOffset(event.key === 'ArrowUp' ? -1 : 1)
    return
  }
  if (event.repeat) return

  if (unmodified && event.key === 'Enter') {
    if (!enterOpensImage(target)) return
    event.preventDefault()
    openImage()
    return
  }

  const command = isMac
    ? event.metaKey && !event.ctrlKey && !event.altKey
    : event.altKey && !event.ctrlKey && !event.metaKey
  if (command && !event.shiftKey) {
    if (isLetter(event, 'f')) {
      event.preventDefault()
      searchInput.value?.focus()
      searchInput.value?.select()
      return
    }
    if (isLetter(event, 'c') && selected.value && !(isMac && hasTextSelection())) {
      event.preventDefault()
      void copyAddress()
      return
    }
  }

  if (!(event.ctrlKey || event.metaKey) || event.key.toLowerCase() !== 'v' || locked.value) return
  if (target?.closest('input, textarea, [contenteditable="true"]')) return
  event.preventDefault()
  void upload(true)
}

function readDimensions(event: Event) {
  const image = event.target as HTMLImageElement
  dimensions.value = `${image.naturalWidth} × ${image.naturalHeight}`
}

function openImage() {
  if (!previewURL.value || previewError.value) return
  originalSize.value = false
  imageDialog.value?.showModal()
}

watch(selected, async (object, _, onCleanup) => {
  imageDialog.value?.close()
  previewURL.value = ''
  previewError.value = ''
  previewLoading.value = Boolean(object)
  dimensions.value = ''
  if (!object) return

  const controller = new AbortController()
  let asset: string | undefined
  onCleanup(() => {
    controller.abort()
    if (asset) URL.revokeObjectURL(asset)
  })
  try {
    const query = new URLSearchParams({ key: object.key })
    const response = await fetch(`/cos-preview?${query}`, { signal: controller.signal })
    if (!response.ok) throw new Error((await response.text()).trim())
    const blob = await response.blob()
    if (controller.signal.aborted) return
    if (!blob.type.startsWith('image/')) throw new Error('此对象无法作为图片预览')
    asset = URL.createObjectURL(blob)
    previewURL.value = asset
  } catch (error) {
    if (!controller.signal.aborted) previewError.value = message(error)
  } finally {
    if (!controller.signal.aborted) previewLoading.value = false
  }
})

watch([trayRefreshPending, locked], ([pending, inUse]) => {
  if (pending && !inUse && ready.value) {
    trayRefreshPending.value = false
    void reload()
  }
})

onMounted(async () => {
  window.addEventListener('keydown', handleShortcut)
  stopTrayListener = Events.On('cosp:tray-uploaded', () => { trayRefreshPending.value = true })
  try {
    config.value = await COSService.Settings()
    if (ready.value) await reload()
  } catch (error) {
    listError.value = message(error)
  } finally {
    booting.value = false
  }
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleShortcut)
  stopTrayListener?.()
  clearTimeout(noticeTimer)
})
</script>

<template>
  <header class="topbar">
    <div class="app-brand">
      <span class="brand-icon"><Icon name="brand" :size="23" /></span>
      <strong>COS 图片管理器</strong>
    </div>
    <button class="button button-light" :disabled="locked" @click="openSettings">
      <Icon name="settings" :size="16" /> 连接设置
    </button>
  </header>

  <main class="workspace">
    <section class="workspace-heading">
      <div class="bucket-heading">
        <h1>存储桶对象</h1>
        <div class="bucket-info" :title="config?.bucket">
          <Icon name="cloud" :size="17" />
          <span v-if="ready" class="bucket-name">{{ config?.bucket }}</span>
          <span v-else>{{ booting ? '读取连接设置…' : '尚未配置存储桶' }}</span>
          <span v-if="ready" class="bucket-region">{{ config?.region }}</span>
        </div>
      </div>
      <div class="upload-actions">
        <button class="button" :disabled="locked || !ready" :title="`粘贴剪贴板图片 (${shortcuts.paste})`" @click="upload(true)">
          <Icon name="clipboard" /> 粘贴上传
        </button>
        <button class="button button-primary" :disabled="locked || !ready" @click="upload(false)">
          <Icon name="upload" /> 上传图片
        </button>
      </div>
    </section>

    <div class="panels">
      <section class="card object-card" aria-label="对象列表">
        <div class="list-bar">
          <form class="search-form" @submit.prevent="search">
            <Icon name="search" :size="17" />
            <input ref="searchInput" v-model="prefixInput" :disabled="!ready" aria-label="对象键前缀"
              :aria-keyshortcuts="shortcuts.searchKeys" :title="`查找对象 (${shortcuts.search})`" placeholder="按对象键前缀查找" />
            <button v-if="prefixInput" class="clear-button" type="button" :disabled="locked" aria-label="清除前缀"
              @click="prefixInput = ''; search()"><Icon name="close" :size="14" /></button>
            <button class="search-button" :disabled="locked || !ready">查找</button>
          </form>
          <button class="icon-button" :disabled="locked || !ready" title="刷新列表" aria-label="刷新列表" @click="reload">
            <Icon name="refresh" :size="17" />
          </button>
          <button class="icon-button delete-icon" :disabled="locked || !ready" title="按对象键删除" aria-label="按对象键删除" @click="openDelete()">
            <Icon name="trash" :size="17" />
          </button>
        </div>

        <p v-if="listError" class="list-error" role="alert"><Icon name="alert" />{{ listError }}</p>
        <div ref="tableScroll" class="table-scroll" :aria-busy="listing || booting">
          <table v-if="objects.length">
            <colgroup><col /><col class="size-col" /><col class="date-col" /></colgroup>
            <thead><tr><th scope="col">对象键</th><th scope="col">大小</th><th scope="col" aria-sort="descending">最后修改 ↓</th></tr></thead>
            <tbody>
              <tr v-for="object in objects" :key="object.key" :class="{ 'selected-row': selected?.key === object.key }">
                <td>
                  <button class="object-button" :aria-pressed="selected?.key === object.key" :title="object.key" @click="selected = object">
                    <span class="file-icon"><Icon name="file" :size="16" /></span>
                    <span class="object-name">{{ object.key }}</span>
                  </button>
                </td>
                <td>{{ formatBytes(object.size) }}</td>
                <td>{{ formatDate(object.lastModified) }}</td>
              </tr>
            </tbody>
          </table>

          <div v-else class="empty-state">
            <template v-if="booting || listing">
              <span class="spinner"></span>
              <strong>正在读取对象</strong>
            </template>
            <template v-else-if="!ready">
              <span class="empty-icon"><Icon name="cloud" :size="31" /></span>
              <strong>连接腾讯云 COS</strong>
              <p>填写 Bucket、Region 和密钥，开始管理图片。</p>
              <button class="button button-primary" @click="openSettings">配置存储桶</button>
            </template>
            <template v-else>
              <span class="empty-icon"><Icon :name="listError ? 'alert' : 'file'" :size="30" /></span>
              <strong>{{ listError ? '读取列表失败' : prefix ? '没有匹配的对象' : '这里还没有对象' }}</strong>
              <p v-if="!listError">{{ prefix ? '可以清除前缀后查看全部对象。' : '上传本地图片，或直接粘贴截图。' }}</p>
              <button v-if="listError" class="button" @click="reload">重试</button>
            </template>
          </div>
        </div>

        <footer class="list-footer">
          <span>{{ busy || (listing ? '正在刷新…' : `本页 ${objects.length} 个对象`) }}</span>
          <div class="pager">
            <button class="icon-button" :disabled="locked || page === 0" aria-label="上一页" title="上一页" @click="changePage(-1)">
              <Icon name="left" :size="16" />
            </button>
            <span>第 {{ page + 1 }} 页</span>
            <button class="icon-button" :disabled="locked || page >= lastPage" aria-label="下一页" title="下一页" @click="changePage(1)">
              <Icon name="right" :size="16" />
            </button>
          </div>
        </footer>
      </section>

      <section class="card preview-card" aria-label="图片预览">
        <div class="preview-heading">
          <span class="preview-title"><Icon name="image" :size="18" /> 图片预览</span>
          <span v-if="dimensions" class="dimensions">{{ dimensions }}</span>
        </div>
        <div class="preview-surface" :aria-busy="previewLoading">
          <div v-if="previewLoading" class="empty-state"><span class="spinner"></span><strong>正在加载图片</strong></div>
          <div v-else-if="previewError" class="empty-state preview-message">
            <span class="empty-icon"><Icon name="alert" :size="26" /></span>
            <strong>无法加载预览</strong><p>{{ previewError }}</p>
          </div>
          <button v-else-if="previewURL" type="button" class="preview-enlarge" aria-label="放大查看图片"
            title="放大查看图片 (Enter)" @click="openImage">
            <img class="preview-image" :src="previewURL" :alt="selected?.key" draggable="false" @load="readDimensions"
              @error="previewError = '图片损坏，或当前 WebView 不支持此格式'" />
            <span class="zoom-icon"><Icon name="zoom" :size="19" /></span>
          </button>
          <div v-else class="empty-state preview-message">
            <span class="empty-icon"><Icon name="image" :size="31" /></span>
            <strong>选择一个对象</strong><p>在左侧选择图片查看预览。</p>
          </div>
        </div>
        <div v-if="selected" class="preview-details">
          <strong :title="selected.key">{{ selected.key }}</strong>
          <span>{{ formatBytes(selected.size) }} <span class="detail-dot">·</span> {{ formatDate(selected.lastModified) }}</span>
          <div class="preview-actions">
            <button class="button" :title="`复制链接 (${shortcuts.copy})`" @click="copyAddress"><Icon name="copy" :size="16" /> 复制链接</button>
            <button class="button button-danger-light" :disabled="locked" @click="openDelete(selected.key)">
              <Icon name="trash" :size="16" /> 删除
            </button>
          </div>
        </div>
      </section>
    </div>
  </main>

  <dialog ref="imageDialog" class="image-dialog" aria-label="放大图片预览" @click.self="imageDialog?.close()">
    <div class="image-dialog-body">
      <header class="image-dialog-toolbar">
        <strong :title="selected?.key">{{ selected?.key }}</strong>
        <span v-if="dimensions" class="dimensions">{{ dimensions }}</span>
        <button type="button" class="button" @click="originalSize = !originalSize">
          {{ originalSize ? '适应窗口' : '原始尺寸' }}
        </button>
        <button type="button" class="icon-button" aria-label="关闭大图" title="关闭 (Esc)" autofocus
          @click="imageDialog?.close()"><Icon name="close" /></button>
      </header>
      <div class="image-dialog-stage" :class="{ 'original-size': originalSize }">
        <img v-if="previewURL" :src="previewURL" :alt="selected?.key" draggable="false" />
      </div>
    </div>
  </dialog>

  <dialog ref="settingsDialog" aria-labelledby="settings-title" @cancel="busy && $event.preventDefault()" @close="settingsForm.secretKey = ''">
    <form class="dialog-body" @submit.prevent="saveSettings">
      <div class="dialog-heading">
        <span class="dialog-icon"><Icon name="settings" :size="22" /></span>
        <button type="button" class="icon-button" :disabled="!!busy" aria-label="关闭设置" @click="settingsDialog?.close()"><Icon name="close" /></button>
      </div>
      <h2 id="settings-title">连接腾讯云 COS</h2>
      <p v-if="config?.source === 'cosp'">已读取用户目录中的 <code>.cos.conf</code>。</p>
      <label>Bucket <input v-model="settingsForm.bucket" required autofocus placeholder="images-1250000000" spellcheck="false" /></label>
      <label>Region <input v-model="settingsForm.region" required placeholder="ap-singapore" spellcheck="false" /></label>
      <label>SecretId <input v-model="settingsForm.secretId" required spellcheck="false" autocomplete="off" /></label>
      <label>SecretKey <input v-model="settingsForm.secretKey" type="password" autocomplete="new-password"
        :required="!config?.hasSecret || settingsForm.secretId.trim() !== config?.secretId"
        :placeholder="config?.hasSecret ? '留空以保留已保存的密钥' : ''" /></label>
      <p v-if="settingsError" class="dialog-error" role="alert">{{ settingsError }}</p>
      <div class="form-actions">
        <button type="button" class="button" :disabled="!!busy" @click="settingsDialog?.close()">取消</button>
        <button class="button button-primary" :disabled="!!busy">{{ busy ? '正在保存…' : '保存设置' }}</button>
      </div>
    </form>
  </dialog>

  <dialog ref="deleteDialog" aria-labelledby="delete-title" @cancel="busy && $event.preventDefault()">
    <form class="dialog-body" @submit.prevent="confirmDelete">
      <div class="dialog-heading">
        <span class="dialog-icon danger"><Icon name="trash" :size="22" /></span>
        <button type="button" class="icon-button" :disabled="!!busy" aria-label="关闭删除确认" @click="deleteDialog?.close()"><Icon name="close" /></button>
      </div>
      <h2 id="delete-title">删除 COS 对象</h2>
      <p>将在 <strong>{{ config?.bucket }}</strong> 中删除下方对象，请检查完整的对象键。</p>
      <label>对象键 <input v-model="deleteKey" required autofocus :disabled="!!busy" placeholder="例如 images/photo.png" spellcheck="false" /></label>
      <p v-if="deleteError" class="dialog-error" role="alert">{{ deleteError }}</p>
      <div class="form-actions">
        <button type="button" class="button" :disabled="!!busy" @click="deleteDialog?.close()">取消</button>
        <button class="button button-danger" :disabled="!!busy || !deleteKey">{{ busy ? '正在删除…' : '确认删除' }}</button>
      </div>
    </form>
  </dialog>

  <div v-if="notice" class="toast" :class="{ 'toast-error': notice.error }" :role="notice.error ? 'alert' : 'status'">
    <Icon :name="notice.error ? 'alert' : 'check'" />
    <span>{{ notice.text }}</span>
    <button class="clear-button" aria-label="关闭通知" @click="notice = undefined"><Icon name="close" :size="15" /></button>
  </div>
</template>
