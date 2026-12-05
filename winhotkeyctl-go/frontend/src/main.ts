import './style.css'
import {
  ApplyMods,
  GenerateAndOpenReport,
  GetOverview,
  ListJournal,
  ListSnapshots,
  OpenExternalURL,
  RestartAsAdmin,
  RunDoctor,
  ScanShortcutStatus,
  UndoSnapshot,
} from '../wailsjs/go/main/App'
import {
  type Lang,
  locales,
  modEnTranslations,
  translateDoctorItem,
  translateLiveValue,
  translateOpDetail,
  translateScanReason,
} from './i18n'

type Overview = Awaited<ReturnType<typeof GetOverview>>
type Mod = Overview['mods'][number]
type ActionResult = Awaited<ReturnType<typeof ApplyMods>>
type SnapshotSummary = Awaited<ReturnType<typeof ListSnapshots>>[number]
type JournalEntry = Awaited<ReturnType<typeof ListJournal>>[number]
type ShortcutScan = Awaited<ReturnType<typeof ScanShortcutStatus>>
type ShortcutState = ShortcutScan['shortcuts'][number]

type TabName = 'mods' | 'history' | 'settings'
type FilterName = 'all' | 'blocked' | 'active' | 'policy' | 'az'
type LiveStatus = 'blocked' | 'restricted' | 'partial' | 'active' | 'unknown'

interface UnifiedItem {
  itemId: string
  keyLabel: string
  title: string
  desc: string
  mod: Mod | null
  scan: ShortcutState | null
  liveStatus: LiveStatus
  policy: boolean
}

function byID<T extends HTMLElement = HTMLElement>(id: string): T {
  return document.getElementById(id) as T
}

function el<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  className = '',
  text = '',
): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag)
  if (className) node.className = className
  if (text) node.textContent = text
  return node
}

function isPolicyMod(m: Mod): boolean {
  return (m.ops ?? []).some((op) => op.kind === 'value')
}

function appendHighlightedKeywords(target: HTMLElement, text: string, highlight: boolean, lang: Lang) {
  if (!highlight) {
    target.textContent = text
    return
  }
  const regex = lang === 'en' ? /\b(disabl(?:e|es|ed))\b/gi : /(禁用)/g
  const parts = text.split(regex)
  const nodes: Node[] = parts
    .filter((p) => p.length > 0)
    .map((p) => {
      const hit = lang === 'en' ? /^disabl(?:e|es|ed)$/i.test(p) : p === '禁用'
      return hit ? el('span', 'kw-danger', p) : document.createTextNode(p)
    })
  target.replaceChildren(...nodes)
}

// ---- 应用状态 ----
let currentLang: Lang = 'zh-CN'
let currentTheme: 'dark' | 'light' = 'dark'
let currentTab: TabName = 'mods'
let currentFilter: FilterName = 'all'
let searchQuery = ''
let activeItemID = ''
const checkedIDs = new Set<string>()
let busy = false

let overviewData: Overview | null = null
let scanData: ShortcutScan | null = null
let snapshotsData: SnapshotSummary[] = []
let journalData: JournalEntry[] = []
let cachedUnifiedItems: UnifiedItem[] = []

function t() {
  return locales[currentLang]
}

function formatTime(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return new Intl.DateTimeFormat(currentLang === 'en' ? 'en-US' : 'zh-CN', {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  }).format(d)
}

// ---- 语言与主题初始化 ----
function initPreferences() {
  const savedLang = localStorage.getItem('winhotkeyctl-lang')
  currentLang = savedLang === 'en' || savedLang === 'zh-CN' ? savedLang : 'zh-CN'

  const savedTheme = localStorage.getItem('winhotkeyctl-theme')
  const prefersLight = window.matchMedia?.('(prefers-color-scheme: light)').matches
  currentTheme = savedTheme === 'light' || savedTheme === 'dark' ? savedTheme : (prefersLight ? 'light' : 'dark')
  applyTheme(currentTheme)
  applyStaticTranslations()
}

const sunIconSVG = `<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41"/></svg>`
const moonIconSVG = `<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/></svg>`

function applyTheme(theme: 'dark' | 'light') {
  currentTheme = theme
  document.documentElement.dataset.theme = theme
  localStorage.setItem('winhotkeyctl-theme', theme)
  const btn = byID('themeBtn')
  btn.innerHTML = theme === 'dark' ? sunIconSVG : moonIconSVG
  btn.title = theme === 'dark' ? t().themeLight : t().themeDark
  renderSettingsView()
}

function setLanguage(lang: Lang) {
  currentLang = lang
  localStorage.setItem('winhotkeyctl-lang', lang)
  document.documentElement.lang = lang
  applyStaticTranslations()
  renderAll()
}

function applyStaticTranslations() {
  const L = t()
  byID('appTitle').textContent = L.appTitle
  byID('adminBtn').textContent = L.adminRestartBtn
  byID('tabModsLabel').textContent = L.tabMods
  byID('tabHistoryLabel').textContent = L.tabHistory
  byID('tabSettingsLabel').textContent = L.tabSettings

  byID('doctorBtn').textContent = L.doctorBtn
  byID('reportBtn').textContent = L.reportBtn
  byID('refreshBtn').textContent = L.refreshBtn
  byID('themeBtn').title = currentTheme === 'dark' ? L.themeLight : L.themeDark

  byID('lblScanNoWin').textContent = L.scanGlobalNoWin
  byID('lblScanSummary').textContent = L.scanSummaryLabel
  byID('rescanBtn').textContent = L.scanBtn
  byID('scanWarnTitle').textContent = L.scanWarnTitle

  byID<HTMLInputElement>('searchInput').placeholder = L.searchPlaceholder
  byID('clearSearchBtn').setAttribute('aria-label', L.clearSearchLabel)
  byID('txtFilterAll').textContent = L.filterAll
  byID('txtFilterBlocked').textContent = L.filterBlocked
  byID('txtFilterActive').textContent = L.filterActive
  byID('txtFilterPolicy').textContent = L.filterPolicy
  byID('txtFilterAZ').textContent = L.filterAZ

  byID('lblRestartCheck').textContent = L.restartCheckLabel
  byID('previewBatchBtn').textContent = L.previewBatch
  byID('enableBatchBtn').textContent = L.enableBatch
  byID('disableBatchBtn').textContent = L.disableBatch

  byID('lblEmptyDetail').textContent = L.emptyDetailHint
  byID('lblDetailDesc').textContent = L.detailSectionDesc
  byID('lblDetailOps').textContent = L.detailSectionOps
  byID('lblDetailTouch').textContent = L.detailSectionTouch
  byID('lblDetailDocs').textContent = L.detailSectionDocs
  byID('detailPreviewBtn').textContent = L.btnPreview

  byID('lblSnapshotsTitle').textContent = L.snapshotsTitle
  byID('lblSnapshotsSub').textContent = L.snapshotsSub
  byID('lblJournalTitle').textContent = L.journalTitle
  byID('lblJournalSub').textContent = L.journalSub

  byID('lblSettingsTitle').textContent = L.settingsTitle
  byID('lblSettingsSub').textContent = L.settingsSub
  byID('lblLangTitle').textContent = L.langSectionTitle
  byID('lblLangSub').textContent = L.langSectionSub
  byID('lblThemeTitle').textContent = L.themeSectionTitle
  byID('lblThemeSub').textContent = L.themeSectionSub
  byID('optThemeDark').textContent = L.themeDark
  byID('optThemeLight').textContent = L.themeLight
  byID('lblDataDirTitle').textContent = L.dataDirSettingTitle
  byID('lblDataDirSub').textContent = L.dataDirSettingSub

  if (!overviewData) {
    byID('dataDirText').textContent = L.connectingText
  }
}

// ---- Toast 提示 ----
function pushToast(message: string, kind: 'info' | 'ok' | 'bad' = 'info', detailAction?: () => void) {
  const L = t()
  const stack = byID('toastStack')
  const toast = el('div', `toast ${kind === 'ok' ? 'is-ok' : kind === 'bad' ? 'is-bad' : ''}`)
  toast.append(el('span', '', message))

  const right = el('div', 'batch-btn-group')
  if (detailAction) {
    const btn = el('button', 'btn btn-xs btn-ghost', L.toastDetailBtn)
    btn.type = 'button'
    btn.addEventListener('click', () => {
      toast.remove()
      detailAction()
    })
    right.append(btn)
  }
  const close = el('button', 'btn-clear', '✕')
  close.type = 'button'
  close.addEventListener('click', () => toast.remove())
  right.append(close)
  toast.append(right)

  stack.append(toast)
  window.setTimeout(() => toast.remove(), detailAction ? 6500 : 4000)
}

// ---- 通用弹窗 ----
const dialog = byID<HTMLDialogElement>('modalDialog')
const modalTitle = byID('modalTitle')
const modalBody = byID('modalBody')
const modalFooter = byID('modalFooter')

function openModal(title: string, contentNodes: Node[], buttons: HTMLButtonElement[]) {
  modalTitle.textContent = title
  modalBody.replaceChildren(...contentNodes)
  modalFooter.replaceChildren(...buttons)
  if (!dialog.open) dialog.showModal()
}

byID('modalCloseX').addEventListener('click', () => dialog.close())
dialog.addEventListener('click', (e) => {
  if (e.target === dialog) dialog.close()
})

function askConfirm(title: string, lines: string[], danger = false): Promise<boolean> {
  const L = t()
  return new Promise((resolve) => {
    let settled = false
    const done = (val: boolean) => {
      if (settled) return
      settled = true
      dialog.close()
      resolve(val)
    }
    const nodes = lines.map((line) => el('p', 'detail-desc', line))
    const cancelBtn = el('button', 'btn', L.modalCancel)
    cancelBtn.type = 'button'
    cancelBtn.addEventListener('click', () => done(false))

    const okBtn = el('button', `btn ${danger ? 'btn-danger' : 'btn-primary'}`, L.modalConfirm)
    okBtn.type = 'button'
    okBtn.addEventListener('click', () => done(true))

    dialog.addEventListener('close', () => {
      if (!settled) {
        settled = true
        resolve(false)
      }
    }, { once: true })

    openModal(title, nodes, [cancelBtn, okBtn])
    okBtn.focus()
  })
}

function showActionDialog(title: string, result: ActionResult, dryRun = false) {
  const L = t()
  const nodes: Node[] = []
  nodes.push(el(
    'p',
    'detail-desc',
    result.success ? (dryRun ? L.actionDryOk : L.actionOk) : L.actionPartialErr,
  ))

  if (result.snapshotId) nodes.push(el('div', 'pill pill-info', L.actionSnapSaved(result.snapshotId)))
  if (result.restarted === 'explorer') nodes.push(el('div', 'pill pill-ok', L.actionExplorerRestarted))
  else if (result.restarted === 'logon_required') nodes.push(el('div', 'pill pill-warn', L.actionLogonRequired))

  const diffs = result.previewChanges ?? []
  if (diffs.length) {
    const wrap = el('div', 'diff-list')
    diffs.forEach((d) => wrap.append(el('div', 'diff-row', d)))
    nodes.push(wrap)
  }

  const logs = result.logs ?? []
  if (logs.length) {
    const wrap = el('div', 'diff-list')
    logs.forEach((l) => wrap.append(el('div', 'diff-row', l)))
    nodes.push(wrap)
  }

  const errs = result.errors ?? []
  if (errs.length) {
    const box = el('div', 'alert alert-warn')
    box.append(el('strong', '', L.actionErrorTitle))
    const ul = el('ul')
    errs.forEach((err) => ul.append(el('li', '', err)))
    box.append(ul)
    nodes.push(box)
  }

  const buttons: HTMLButtonElement[] = []
  if (result.needAdmin) {
    const adminRetry = el('button', 'btn btn-amber', L.adminRestartBtn)
    adminRetry.type = 'button'
    adminRetry.addEventListener('click', () => {
      dialog.close()
      void triggerAdminRestart()
    })
    buttons.push(adminRetry)
  }
  const closeBtn = el('button', 'btn btn-primary', L.modalClose)
  closeBtn.type = 'button'
  closeBtn.addEventListener('click', () => dialog.close())
  buttons.push(closeBtn)

  openModal(title, nodes, buttons)
}

// ---- 安全异步包装 ----
async function runTask(work: () => Promise<void>) {
  if (busy) return
  busy = true
  document.body.setAttribute('aria-busy', 'true')
  try {
    await work()
  } catch (err) {
    pushToast(t().toastFailed(String(err)), 'bad')
  } finally {
    busy = false
    document.body.removeAttribute('aria-busy')
    updateBatchButtons()
  }
}

// ---- 融合模型构建（Mod + 实时检测） ----
function localizeMod(m: Mod): { keyLabel: string; title: string; desc: string } {
  if (currentLang === 'en') {
    const tr = modEnTranslations[m.id]
    if (tr) {
      return {
        keyLabel: tr.keyLabel ?? m.keyLabel,
        title: tr.title,
        desc: tr.desc,
      }
    }
  }
  return {
    keyLabel: m.keyLabel || m.id,
    title: m.title || m.rawName,
    desc: m.desc,
  }
}

function scanMapByKey(): Map<string, ShortcutState> {
  const map = new Map<string, ShortcutState>()
  for (const s of scanData?.shortcuts ?? []) {
    map.set(s.key.toUpperCase(), s)
  }
  return map
}

function modMapByKey(): Map<string, Mod> {
  const map = new Map<string, Mod>()
  for (const m of overviewData?.mods ?? []) {
    if (m.keyLabel.toUpperCase().startsWith('WIN+')) {
      map.set(m.keyLabel.toUpperCase(), m)
    }
  }
  return map
}

function resolveModLiveStatus(m: Mod, scan: ShortcutState | null): LiveStatus {
  if (m.status === 'enabled') return 'blocked'
  if (m.status === 'partial') return 'partial'
  if (scan) {
    if (scan.status === 'blocked') return 'blocked'
    if (scan.status === 'restricted') return 'restricted'
    if (scan.status === 'unknown') return 'unknown'
  }
  if (m.id === 'no-win-keys' && scanData?.noWinKeys === 'on') return 'blocked'
  return 'active'
}

function resolveScanStatus(s: ShortcutState): LiveStatus {
  if (s.status === 'blocked') return 'blocked'
  if (s.status === 'restricted') return 'restricted'
  if (s.status === 'unknown') return 'unknown'
  return 'active'
}

function statusDisplay(status: LiveStatus): { text: string; pillClass: string; dotClass: string } {
  const L = t()
  switch (status) {
    case 'blocked':
      return { text: L.statusBlocked, pillClass: 'pill-ok', dotClass: 'is-enabled' }
    case 'restricted':
      return { text: L.statusRestricted, pillClass: 'pill-warn', dotClass: 'is-partial' }
    case 'partial':
      return { text: L.statusPartial, pillClass: 'pill-warn', dotClass: 'is-partial' }
    case 'unknown':
      return { text: L.statusUnknown, pillClass: 'pill-bad', dotClass: '' }
    default:
      return { text: L.statusActive, pillClass: '', dotClass: '' }
  }
}

function buildUnifiedItems(): UnifiedItem[] {
  const sMap = scanMapByKey()
  const mMap = modMapByKey()

  if (currentFilter === 'az') {
    const shortcuts = scanData?.shortcuts ?? []
    return shortcuts.map((s) => {
      const m = mMap.get(s.key.toUpperCase()) ?? null
      if (m) {
        const loc = localizeMod(m)
        return {
          itemId: m.id,
          keyLabel: loc.keyLabel,
          title: loc.title,
          desc: loc.desc,
          mod: m,
          scan: s,
          liveStatus: resolveModLiveStatus(m, s),
          policy: isPolicyMod(m),
        }
      }
      return {
        itemId: `scan:${s.key}`,
        keyLabel: s.key,
        title: s.title || t().unnamedKey,
        desc: t().unconfiguredKeyDesc,
        mod: null,
        scan: s,
        liveStatus: resolveScanStatus(s),
        policy: false,
      }
    })
  }

  const mods = overviewData?.mods ?? []
  const items: UnifiedItem[] = mods.map((m) => {
    const loc = localizeMod(m)
    const scan = sMap.get(m.keyLabel.toUpperCase()) ?? null
    return {
      itemId: m.id,
      keyLabel: loc.keyLabel,
      title: loc.title,
      desc: loc.desc,
      mod: m,
      scan,
      liveStatus: resolveModLiveStatus(m, scan),
      policy: isPolicyMod(m),
    }
  })

  return items.filter((item) => {
    if (currentFilter === 'blocked') {
      return item.liveStatus === 'blocked' || item.liveStatus === 'restricted' || item.liveStatus === 'partial'
    }
    if (currentFilter === 'active') return item.liveStatus === 'active'
    if (currentFilter === 'policy') return item.policy
    return true
  })
}

function rebuildUnifiedCache() {
  cachedUnifiedItems = buildUnifiedItems()
}

function getFilteredItems(): UnifiedItem[] {
  const q = searchQuery.trim().toLowerCase()
  if (!q) return cachedUnifiedItems
  return cachedUnifiedItems.filter((it) => {
    const hay = `${it.itemId} ${it.keyLabel} ${it.title} ${it.desc}`.toLowerCase()
    return hay.includes(q)
  })
}

// ---- 渲染：顶栏与检测条 ----
function renderTopAndTelemetry() {
  const L = t()
  if (!overviewData) return

  const adminBadge = byID('adminBadge')
  adminBadge.textContent = overviewData.isAdmin ? L.adminBadge : L.userBadge
  adminBadge.className = `pill ${overviewData.isAdmin ? 'pill-ok' : 'pill-info'}`
  byID<HTMLButtonElement>('adminBtn').hidden = overviewData.isAdmin

  const dh = overviewData.disabledHotkeys
  const dhText = dh || L.emptyValue
  const dhBadge = byID('dhBadge')
  dhBadge.textContent = `${L.disabledHotkeysPrefix}: ${dhText}`
  dhBadge.title = `${L.disabledHotkeysPrefix}: ${dhText}`

  byID('dataDirText').textContent = `${L.dataDirPrefix}${overviewData.dataDir}`
  byID('dataDirText').title = overviewData.dataDir

  const mods = overviewData.mods ?? []
  const sMap = scanMapByKey()
  const unifiedMods = mods.map((m) => resolveModLiveStatus(m, sMap.get(m.keyLabel.toUpperCase()) ?? null))
  const blockedModCount = unifiedMods.filter((st) => st === 'blocked' || st === 'restricted' || st === 'partial').length
  const activeModCount = unifiedMods.filter((st) => st === 'active').length

  byID('tabModsCount').textContent = `${blockedModCount}/${mods.length}`
  byID('tabSnapCount').textContent = String(overviewData.snapshotCount)

  byID('cntAll').textContent = String(mods.length)
  byID('cntBlocked').textContent = String(blockedModCount)
  byID('cntActive').textContent = String(activeModCount)
  byID('cntPolicy').textContent = String(mods.filter(isPolicyMod).length)
  byID('cntAZ').textContent = String(scanData?.shortcuts?.length ?? 26)

  // 检测横幅
  if (scanData) {
    byID('valScanNoWin').textContent =
      scanData.noWinKeys === 'on' ? L.scanNoWinOn : scanData.noWinKeys === 'off' ? L.scanNoWinOff : L.scanNoWinUnknown
    byID('valScanDh').textContent = scanData.disabledHotkeysKnown ? (scanData.disabledHotkeys || L.emptyValue) : L.scanNoWinUnknown

    const counts = { blocked: 0, restricted: 0, active: 0 }
    for (const s of scanData.shortcuts ?? []) {
      const st = resolveScanStatus(s)
      if (st === 'blocked') counts.blocked++
      else if (st === 'restricted') counts.restricted++
      else if (st === 'active') counts.active++
    }
    byID('valScanSummary').textContent = currentLang === 'en'
      ? `${L.statusBlocked} ${counts.blocked} · ${L.statusRestricted} ${counts.restricted} · ${L.statusActive} ${counts.active}`
      : `已屏蔽 ${counts.blocked} · 受限 ${counts.restricted} · 生效中 ${counts.active}`

    const warnings = scanData.warnings ?? []
    byID('scanWarnBox').hidden = warnings.length === 0
    byID('scanWarnList').replaceChildren(...warnings.map((w) => el('li', '', w)))
  }
}

// ---- 渲染：统一列表 ----
function renderModList() {
  const L = t()
  const listEl = byID('modList')
  const visible = getFilteredItems()
  if (!visible.length) {
    listEl.replaceChildren(el('div', 'list-empty', L.emptyListText))
    updateBatchButtons()
    return
  }

  if (!visible.some((it) => it.itemId === activeItemID)) {
    activeItemID = visible[0].itemId
  }

  const rows = visible.map((it) => {
    const row = el('div', `mod-row ${it.itemId === activeItemID ? 'is-active' : ''}`)
    row.setAttribute('role', 'option')
    row.setAttribute('aria-selected', String(it.itemId === activeItemID))

    if (it.mod) {
      const modRef = it.mod
      const cb = document.createElement('input')
      cb.type = 'checkbox'
      cb.checked = checkedIDs.has(modRef.id)
      cb.setAttribute('aria-label', it.title)
      cb.addEventListener('click', (e) => {
        e.stopPropagation()
        if (cb.checked) checkedIDs.add(modRef.id)
        else checkedIDs.delete(modRef.id)
        updateBatchButtons()
      })
      row.append(cb)
    } else {
      row.append(el('span', 'cb-spacer'))
    }

    const disp = statusDisplay(it.liveStatus)
    const dot = el('span', `status-dot ${disp.dotClass}`)
    const keycap = el('span', `keycap ${it.liveStatus === 'blocked' ? 'is-on' : ''}`, it.keyLabel)

    const text = el('div', 'mod-row-text')
    const titleSpan = el('span', 'mod-row-title')
    appendHighlightedKeywords(titleSpan, it.title, it.policy, currentLang)
    text.append(titleSpan, el('span', 'mod-row-id', it.mod ? it.mod.id : it.keyLabel))

    const statusPill = el('span', `pill ${disp.pillClass}`, disp.text)
    row.append(dot, keycap, text, statusPill)

    row.addEventListener('click', () => {
      activeItemID = it.itemId
      renderModList()
      renderDetail()
    })
    return row
  })

  listEl.replaceChildren(...rows)
  updateBatchButtons()
}

function updateBatchButtons() {
  const L = t()
  const n = checkedIDs.size
  byID('selectionSummary').textContent = n > 0 ? L.selectedCount(n) : L.selectionHint
  byID<HTMLButtonElement>('previewBatchBtn').disabled = n === 0 || busy
  byID<HTMLButtonElement>('enableBatchBtn').disabled = n === 0 || busy
  byID<HTMLButtonElement>('disableBatchBtn').disabled = n === 0 || busy

  const selectable = getFilteredItems().filter((it) => it.mod !== null)
  const allChecked = selectable.length > 0 && selectable.every((it) => checkedIDs.has(it.mod!.id))
  byID('selectAllBtn').textContent = allChecked ? L.cancelSelect : L.selectAll
  byID<HTMLButtonElement>('selectAllBtn').disabled = selectable.length === 0
}

// ---- 渲染：右侧详情（融合检测依据 + 注册表实况） ----
function renderDetail() {
  const L = t()
  const item = cachedUnifiedItems.find((it) => it.itemId === activeItemID)
    ?? getFilteredItems().find((it) => it.itemId === activeItemID)
    ?? null

  const emptyEl = byID('detailEmpty')
  const contentEl = byID('detailContent')
  if (!item) {
    emptyEl.hidden = false
    contentEl.hidden = true
    return
  }
  emptyEl.hidden = true
  contentEl.hidden = false

  const keycap = byID('detailKeycap')
  keycap.textContent = item.keyLabel
  keycap.className = `keycap keycap-lg ${item.liveStatus === 'blocked' ? 'is-on' : ''}`

  byID('detailTitle').textContent = item.title
  byID('detailId').textContent = item.mod ? item.mod.id : item.keyLabel

  const disp = statusDisplay(item.liveStatus)
  const stPill = byID('detailStatusPill')
  stPill.textContent = disp.text
  stPill.className = `pill ${disp.pillClass}`

  const scopePill = byID('detailScopePill')
  const restartPill = byID('detailRestartPill')
  const opsBox = byID('detailOps')
  const actionCard = byID('detailActionCard')
  const touchWrap = byID('detailTouchWrap')
  const docsWrap = byID('detailDocsWrap')

  appendHighlightedKeywords(byID('detailDesc'), item.desc, item.policy, currentLang)

  if (item.mod) {
    const mod = item.mod
    scopePill.textContent = item.policy ? L.scopePolicy : L.scopeShortcut
    scopePill.className = `pill ${item.policy ? 'pill-bad' : 'pill-info'}`

    restartPill.hidden = false
    restartPill.textContent = mod.restart === 'explorer' ? L.restartExplorer : mod.restart === 'logon' ? L.restartLogon : L.restartNone

    const opNodes: Node[] = (mod.ops ?? []).map((op) => {
      const row = el('div', 'op-row')
      const head = el('div', 'op-head')
      head.append(
        el('span', `pill ${op.hit ? 'pill-ok' : ''}`, op.hit ? L.opHit : L.opMiss),
        el('span', 'op-detail', translateOpDetail(op.detail, currentLang)),
      )
      row.append(head, el('div', 'op-live', `${L.opCurrentVal} = ${translateLiveValue(op.live, currentLang)}`))
      return row
    })

    if (item.scan?.reasons?.length) {
      const reasonRow = el('div', 'op-row')
      const head = el('div', 'op-head')
      head.append(
        el('span', 'pill pill-info', L.scanReasonsTitle),
        el('span', 'op-detail', item.scan.reasons.map((r) => translateScanReason(r, currentLang)).join(' · ')),
      )
      reasonRow.append(head)
      opNodes.push(reasonRow)
    }
    opsBox.replaceChildren(...opNodes)

    actionCard.hidden = false
    const toggleBtn = byID<HTMLButtonElement>('detailToggleBtn')
    const isOn = mod.status === 'enabled'
    toggleBtn.textContent = isOn ? L.btnRestoreDefault : (item.policy ? L.btnDisableFeature : L.btnBlockShortcut)
    toggleBtn.className = `btn btn-lg ${isOn ? 'btn-success' : (item.policy ? 'btn-danger' : 'btn-primary')}`

    const hints: string[] = []
    if (item.policy) hints.push(L.hintPolicy)
    if (mod.restart === 'logon') hints.push(L.hintRestartLogon)
    else if (mod.restart === 'explorer') hints.push(L.hintRestartExplorer)
    byID('detailHint').textContent = hints.join(' ') || L.hintDefault

    if (mod.lastTouch) {
      touchWrap.hidden = false
      const act = mod.lastTouch.action === 'undo' ? L.journalUndo : L.journalApply
      byID('detailTouch').textContent = `${formatTime(mod.lastTouch.ts)} · ${act} · ${L.journalSnapLabel} ${mod.lastTouch.snapshot}`
    } else {
      touchWrap.hidden = true
    }

    docsWrap.hidden = false
    const docsEl = byID('detailDocs')
    if (mod.docs?.length) {
      docsEl.replaceChildren(...mod.docs.map((url) => {
        const btn = el('button', 'doc-link', `↗ ${url}`)
        btn.type = 'button'
        btn.addEventListener('click', () => void runTask(async () => { await OpenExternalURL(url) }))
        return btn
      }))
    } else {
      docsEl.replaceChildren(el('span', 'muted-text', L.noDocs))
    }
  } else {
    // 仅检测、无独立规则文件的原生 A-Z 键
    scopePill.textContent = L.unconfiguredKeyBadge
    scopePill.className = 'pill'
    restartPill.hidden = true
    actionCard.hidden = true
    touchWrap.hidden = true
    docsWrap.hidden = true

    const reasons = item.scan?.reasons ?? []
    if (reasons.length) {
      opsBox.replaceChildren(...reasons.map((r) => {
        const row = el('div', 'op-row')
        const head = el('div', 'op-head')
        head.append(el('span', 'pill pill-info', L.scanReasonsTitle), el('span', 'op-detail', translateScanReason(r, currentLang)))
        row.append(head)
        return row
      }))
    } else {
      opsBox.replaceChildren(el('p', 'muted-text', L.noBlockReasons))
    }
  }
}

// ---- 渲染：快照与账本 ----
function renderHistoryView() {
  const L = t()
  byID('snapTotalBadge').textContent = L.snapshotUnit(snapshotsData.length)
  const snapList = byID('snapshotList')
  if (!snapshotsData.length) {
    snapList.replaceChildren(el('div', 'list-empty', L.noSnapshots))
  } else {
    snapList.replaceChildren(...snapshotsData.map((s) => {
      const card = el('div', 'history-card')
      const top = el('div', 'history-card-top')
      const titleWrap = el('div')
      titleWrap.append(
        el('code', '', s.snapshotId),
        el('div', 'history-meta', `${formatTime(s.createdAt)} · ${s.tag}`),
      )
      const restoreBtn = el('button', 'btn btn-xs btn-amber', L.restoreSnapshotBtn)
      restoreBtn.type = 'button'
      restoreBtn.addEventListener('click', () => void handleUndo(s.snapshotId))
      top.append(titleWrap, restoreBtn)
      card.append(top)

      if (s.mods?.length) {
        const tags = el('div', 'tag-wrap')
        s.mods.forEach((m) => tags.append(el('span', 'pill pill-mono', m)))
        card.append(tags)
      }
      return card
    }))
  }

  const jList = byID('journalList')
  if (!journalData.length) {
    jList.replaceChildren(el('div', 'list-empty', L.noJournal))
  } else {
    jList.replaceChildren(...journalData.map((e) => {
      const card = el('div', 'history-card')
      const top = el('div', 'history-card-top')
      const actPill = el('span', `pill ${e.action === 'undo' ? 'pill-warn' : 'pill-info'}`, e.action === 'undo' ? L.journalUndo : L.journalApply)
      top.append(actPill, el('span', 'history-meta', `${formatTime(e.ts)} · ${L.journalSnapLabel} ${e.snapshot}`))
      card.append(top)

      const tags = el('div', 'tag-wrap')
      ;(e.mods ?? []).forEach((m) => tags.append(el('span', 'pill pill-ok pill-mono', `+ ${m}`)))
      ;(e.reverted ?? []).forEach((m) => tags.append(el('span', 'pill pill-warn pill-mono', `↺ ${m}`)))
      if (tags.childElementCount) card.append(tags)

      if (e.errors?.length) {
        card.append(el('p', 'muted-text', `${L.journalErrLabel}${e.errors.join('；')}`))
      }
      return card
    }))
  }
}

// ---- 渲染：设置页 ----
function renderSettingsView() {
  byID<HTMLSelectElement>('langSelect').value = currentLang
  byID<HTMLSelectElement>('themeSelect').value = currentTheme
  if (overviewData) {
    const pathEl = byID('valSettingsDataDir')
    pathEl.textContent = overviewData.dataDir
    pathEl.title = overviewData.dataDir
  }
}

function renderAll() {
  rebuildUnifiedCache()
  renderTopAndTelemetry()
  renderModList()
  renderDetail()
  renderHistoryView()
  renderSettingsView()
}

// ---- 业务动作 ----
async function refreshAll() {
  const [ov, scan, snaps, jnl] = await Promise.all([
    GetOverview(),
    ScanShortcutStatus(),
    ListSnapshots(),
    ListJournal(30),
  ])
  overviewData = ov
  scanData = scan
  snapshotsData = snaps ?? []
  journalData = jnl ?? []

  const validIDs = new Set((ov.mods ?? []).map((m) => m.id))
  for (const id of checkedIDs) {
    if (!validIDs.has(id)) checkedIDs.delete(id)
  }

  renderAll()
}

async function runApply(enableIds: string[], disableIds: string[], dryRun: boolean) {
  const L = t()
  if (!enableIds.length && !disableIds.length) return
  const restartExplorer = byID<HTMLInputElement>('restartCheck').checked

  if (!dryRun) {
    const mods = overviewData?.mods ?? []
    const labelOf = (id: string) => {
      const m = mods.find((item) => item.id === id)
      return m ? `${localizeMod(m).keyLabel} · ${localizeMod(m).title}` : id
    }
    const hasPolicyEnable = enableIds.some((id) => {
      const m = mods.find((item) => item.id === id)
      return m ? isPolicyMod(m) : false
    })

    const sep = currentLang === 'en' ? ', ' : '、'
    const lines: string[] = []
    if (enableIds.length) lines.push(L.confirmEnableLine(enableIds.map(labelOf).join(sep)))
    if (disableIds.length) lines.push(L.confirmDisableLine(disableIds.map(labelOf).join(sep)))
    if (hasPolicyEnable) lines.push(L.confirmPolicyWarn)
    lines.push(L.confirmSnapNote)
    if (restartExplorer) lines.push(L.confirmRestartNote)

    const ok = await askConfirm(hasPolicyEnable ? L.confirmPolicyTitle : L.confirmApplyTitle, lines, hasPolicyEnable)
    if (!ok) return
  }

  const res = await ApplyMods({ enableIds, disableIds, restartExplorer, dryRun })
  if (dryRun || !res.success || res.needAdmin) {
    showActionDialog(dryRun ? L.previewTitle : L.actionResultTitle, res, dryRun)
  } else if (!res.snapshotId) {
    pushToast(L.toastNoChanges, 'info')
  } else {
    pushToast(
      L.toastSaved(res.snapshotId),
      'ok',
      () => showActionDialog(L.actionDetailTitle, res, false),
    )
  }

  if (!dryRun) {
    if (res.success) checkedIDs.clear()
    await refreshAll()
  }
}

async function handleUndo(snapshotID: string) {
  const L = t()
  const restartExplorer = byID<HTMLInputElement>('restartCheck').checked
  const ok = await askConfirm(L.confirmUndoTitle, [
    L.confirmUndoAsk(snapshotID),
    L.confirmUndoNote,
    restartExplorer ? L.confirmUndoRestart : '',
  ].filter(Boolean))
  if (!ok) return

  await runTask(async () => {
    const res = await UndoSnapshot(snapshotID, restartExplorer)
    if (!res.success || res.needAdmin) {
      showActionDialog(L.undoResultTitle, res)
    } else {
      pushToast(L.toastUndone(snapshotID), 'ok', () => showActionDialog(L.undoDetailTitle, res))
    }
    await refreshAll()
  })
}

async function triggerAdminRestart() {
  const L = t()
  const ok = await askConfirm(L.confirmAdminTitle, [L.confirmAdminLine1, L.confirmAdminLine2])
  if (!ok) return
  await runTask(async () => {
    await RestartAsAdmin()
  })
}

function switchTab(tab: TabName) {
  currentTab = tab
  document.querySelectorAll<HTMLButtonElement>('.tab-btn').forEach((btn) => {
    btn.classList.toggle('is-active', btn.dataset.tab === tab)
  })
  byID('view-mods').hidden = tab !== 'mods'
  byID('view-history').hidden = tab !== 'history'
  byID('view-settings').hidden = tab !== 'settings'
}

// ---- 事件绑定 ----
document.querySelectorAll<HTMLButtonElement>('.tab-btn').forEach((btn) => {
  btn.addEventListener('click', () => switchTab((btn.dataset.tab as TabName) || 'mods'))
})

const searchInput = byID<HTMLInputElement>('searchInput')
const clearSearchBtn = byID<HTMLButtonElement>('clearSearchBtn')
searchInput.addEventListener('input', () => {
  searchQuery = searchInput.value
  clearSearchBtn.hidden = searchQuery.length === 0
  renderModList()
  renderDetail()
})
clearSearchBtn.addEventListener('click', () => {
  searchInput.value = ''
  searchQuery = ''
  clearSearchBtn.hidden = true
  renderModList()
  renderDetail()
  searchInput.focus()
})

document.querySelectorAll<HTMLButtonElement>('.chip').forEach((chip) => {
  chip.addEventListener('click', () => {
    currentFilter = (chip.dataset.filter as FilterName) || 'all'
    document.querySelectorAll('.chip').forEach((c) => c.classList.remove('is-active'))
    chip.classList.add('is-active')
    rebuildUnifiedCache()
    renderModList()
    renderDetail()
  })
})

byID('selectAllBtn').addEventListener('click', () => {
  const selectable = getFilteredItems().filter((it) => it.mod !== null)
  const allChecked = selectable.length > 0 && selectable.every((it) => checkedIDs.has(it.mod!.id))
  if (allChecked) selectable.forEach((it) => checkedIDs.delete(it.mod!.id))
  else selectable.forEach((it) => checkedIDs.add(it.mod!.id))
  renderModList()
})

byID('previewBatchBtn').addEventListener('click', () => void runTask(async () => {
  const ids = [...checkedIDs]
  const enableIds = ids.filter((id) => overviewData?.mods.find((m) => m.id === id)?.status !== 'enabled')
  const disableIds = ids.filter((id) => overviewData?.mods.find((m) => m.id === id)?.status === 'enabled')
  await runApply(enableIds, disableIds, true)
}))
byID('enableBatchBtn').addEventListener('click', () => void runTask(() => runApply([...checkedIDs], [], false)))
byID('disableBatchBtn').addEventListener('click', () => void runTask(() => runApply([], [...checkedIDs], false)))

byID('detailToggleBtn').addEventListener('click', () => void runTask(async () => {
  const item = cachedUnifiedItems.find((it) => it.itemId === activeItemID)
  if (!item?.mod) return
  if (item.mod.status === 'enabled') await runApply([], [item.mod.id], false)
  else await runApply([item.mod.id], [], false)
}))

byID('detailPreviewBtn').addEventListener('click', () => void runTask(async () => {
  const item = cachedUnifiedItems.find((it) => it.itemId === activeItemID)
  if (!item?.mod) return
  if (item.mod.status === 'enabled') await runApply([], [item.mod.id], true)
  else await runApply([item.mod.id], [], true)
}))

byID('rescanBtn').addEventListener('click', () => void runTask(async () => {
  await refreshAll()
  pushToast(t().toastRefreshed, 'ok')
}))

byID('refreshBtn').addEventListener('click', () => void runTask(async () => {
  await refreshAll()
  pushToast(t().toastRefreshed, 'ok')
}))

byID('adminBtn').addEventListener('click', () => void triggerAdminRestart())

byID('doctorBtn').addEventListener('click', () => void runTask(async () => {
  const L = t()
  const items = await RunDoctor()
  const rows = (items ?? []).map((it) => {
    const row = el('div', 'doctor-row')
    const badge = el(
      'span',
      `pill ${it.status === 'ok' ? 'pill-ok' : it.status === 'warn' ? 'pill-warn' : 'pill-bad'}`,
      it.status.toUpperCase(),
    )
    const info = el('div')
    const localized = translateDoctorItem(it.name, it.detail, currentLang)
    info.append(el('strong', '', localized.name), el('p', 'muted-text', localized.detail))
    row.append(badge, info)
    return row
  })
  const closeBtn = el('button', 'btn btn-primary', L.modalDone)
  closeBtn.type = 'button'
  closeBtn.addEventListener('click', () => dialog.close())
  openModal(L.doctorTitle, rows.length ? rows : [el('p', 'muted-text', L.noDoctorItems)], [closeBtn])
}))

byID('reportBtn').addEventListener('click', () => void runTask(async () => {
  const L = t()
  const openInBrowser = await new Promise<boolean | null>((resolve) => {
    let settled = false
    const done = (val: boolean | null) => {
      if (settled) return
      settled = true
      dialog.close()
      resolve(val)
    }
    const p = el('p', 'detail-desc', L.reportBody)
    const genOnly = el('button', 'btn', L.reportOnlyFile)
    genOnly.type = 'button'
    genOnly.addEventListener('click', () => done(false))
    const genOpen = el('button', 'btn btn-primary', L.reportAndOpen)
    genOpen.type = 'button'
    genOpen.addEventListener('click', () => done(true))
    dialog.addEventListener('close', () => {
      if (!settled) {
        settled = true
        resolve(null)
      }
    }, { once: true })
    openModal(L.reportTitle, [p], [genOnly, genOpen])
  })
  if (openInBrowser === null) return
  const path = await GenerateAndOpenReport(openInBrowser)
  pushToast(L.toastReportSaved(path), 'ok')
}))

byID('themeBtn').addEventListener('click', () => {
  applyTheme(currentTheme === 'dark' ? 'light' : 'dark')
})

byID('langSelect').addEventListener('change', (e) => {
  const val = (e.target as HTMLSelectElement).value
  setLanguage(val === 'en' ? 'en' : 'zh-CN')
})
byID('themeSelect').addEventListener('change', (e) => {
  const val = (e.target as HTMLSelectElement).value
  applyTheme(val === 'light' ? 'light' : 'dark')
})

window.addEventListener('keydown', (e) => {
  if ((e.ctrlKey && e.key.toLowerCase() === 'f') || (e.key === '/' && document.activeElement?.tagName !== 'INPUT')) {
    if (currentTab === 'mods') {
      e.preventDefault()
      searchInput.focus()
      searchInput.select()
    }
  }
})

// ---- 启动 ----
initPreferences()
void runTask(refreshAll)
