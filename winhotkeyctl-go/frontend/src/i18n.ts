export type Lang = 'zh-CN' | 'en'

export interface ModTranslation {
  keyLabel?: string
  title: string
  desc: string
}

export interface LocaleBundle {
  appTitle: string
  adminBadge: string
  userBadge: string
  adminRestartBtn: string
  disabledHotkeysPrefix: string
  emptyValue: string
  notSetValue: string
  dataDirPrefix: string
  connectingText: string

  tabMods: string
  tabHistory: string
  tabSettings: string

  doctorBtn: string
  reportBtn: string
  refreshBtn: string

  scanGlobalNoWin: string
  scanNoWinOn: string
  scanNoWinOff: string
  scanNoWinUnknown: string
  scanSummaryLabel: string
  scanBtn: string
  scanWarnTitle: string

  searchPlaceholder: string
  clearSearchLabel: string
  filterAll: string
  filterBlocked: string
  filterActive: string
  filterPolicy: string
  filterAZ: string

  restartCheckLabel: string
  selectionHint: string
  selectedCount: (n: number) => string
  selectAll: string
  cancelSelect: string
  previewBatch: string
  enableBatch: string
  disableBatch: string

  emptyDetailHint: string
  detailSectionDesc: string
  detailSectionOps: string
  detailSectionTouch: string
  detailSectionDocs: string
  noDocs: string

  statusBlocked: string
  statusRestricted: string
  statusPartial: string
  statusActive: string
  statusUnknown: string

  scopePolicy: string
  scopeShortcut: string
  restartExplorer: string
  restartLogon: string
  restartNone: string

  opHit: string
  opMiss: string
  opCurrentVal: string

  btnDisableFeature: string
  btnBlockShortcut: string
  btnRestoreDefault: string
  btnPreview: string

  hintPolicy: string
  hintRestartLogon: string
  hintRestartExplorer: string
  hintDefault: string

  unconfiguredKeyBadge: string
  unconfiguredKeyDesc: string
  scanReasonsTitle: string
  noBlockReasons: string
  emptyListText: string
  unnamedKey: string

  snapshotsTitle: string
  snapshotsSub: string
  snapshotUnit: (n: number) => string
  noSnapshots: string
  restoreSnapshotBtn: string

  journalTitle: string
  journalSub: string
  noJournal: string
  journalUndo: string
  journalApply: string
  journalSnapLabel: string
  journalErrLabel: string

  settingsTitle: string
  settingsSub: string
  langSectionTitle: string
  langSectionSub: string
  themeSectionTitle: string
  themeSectionSub: string
  themeDark: string
  themeLight: string
  dataDirSettingTitle: string
  dataDirSettingSub: string

  modalCancel: string
  modalConfirm: string
  modalClose: string
  modalDone: string
  confirmPolicyTitle: string
  confirmApplyTitle: string
  confirmEnableLine: (names: string) => string
  confirmDisableLine: (names: string) => string
  confirmPolicyWarn: string
  confirmSnapNote: string
  confirmRestartNote: string

  confirmUndoTitle: string
  confirmUndoAsk: (id: string) => string
  confirmUndoNote: string
  confirmUndoRestart: string

  confirmAdminTitle: string
  confirmAdminLine1: string
  confirmAdminLine2: string

  doctorTitle: string
  noDoctorItems: string

  reportTitle: string
  reportBody: string
  reportOnlyFile: string
  reportAndOpen: string

  previewTitle: string
  actionResultTitle: string
  actionDetailTitle: string
  undoResultTitle: string
  undoDetailTitle: string
  actionDryOk: string
  actionOk: string
  actionPartialErr: string
  actionSnapSaved: (id: string) => string
  actionExplorerRestarted: string
  actionLogonRequired: string
  actionErrorTitle: string

  toastSaved: (id: string) => string
  toastNoChanges: string
  toastUndone: (id: string) => string
  toastRefreshed: string
  toastReportSaved: (path: string) => string
  toastFailed: (err: string) => string
  toastDetailBtn: string
}

export const locales: Record<Lang, LocaleBundle> = {
  'zh-CN': {
    appTitle: 'winhotkeyctl',
    adminBadge: '管理员权限',
    userBadge: '普通权限 (HKCU)',
    adminRestartBtn: '以管理员重启',
    disabledHotkeysPrefix: 'DisabledHotkeys',
    emptyValue: '<空>',
    notSetValue: '<缺省>',
    dataDirPrefix: '数据目录：',
    connectingText: '正在连接本地注册表引擎…',

    tabMods: '快捷键与检测',
    tabHistory: '快照与账本',
    tabSettings: '设置',

    doctorBtn: '自检',
    reportBtn: '报告',
    refreshBtn: '刷新',

    scanGlobalNoWin: '全局 NoWinKeys',
    scanNoWinOn: '已开启',
    scanNoWinOff: '未开启',
    scanNoWinUnknown: '无法读取',
    scanSummaryLabel: '实时状态',
    scanBtn: '重新检测',
    scanWarnTitle: '检测提示',

    searchPlaceholder: '搜索热键、名称、ID 或说明 (Ctrl+F)…',
    clearSearchLabel: '清空搜索',
    filterAll: '全部',
    filterBlocked: '已屏蔽',
    filterActive: '生效中',
    filterPolicy: '系统功能级',
    filterAZ: 'A–Z 全键',

    restartCheckLabel: '需要时自动重启资源管理器',
    selectionHint: '勾选左侧复选框可批量操作',
    selectedCount: (n) => `已勾选 ${n} 项`,
    selectAll: '全选',
    cancelSelect: '取消',
    previewBatch: '预演差异',
    enableBatch: '批量启用',
    disableBatch: '批量停用',

    emptyDetailHint: '从左侧选择一条快捷键查看实时状态或修改配置',
    detailSectionDesc: '说明',
    detailSectionOps: '实时检测与注册表实况',
    detailSectionTouch: '最近操作留痕',
    detailSectionDocs: '文档溯源',
    noDocs: '暂无参考链接',

    statusBlocked: '已屏蔽',
    statusRestricted: '受策略限制',
    statusPartial: '部分生效',
    statusActive: '生效中',
    statusUnknown: '无法判定',

    scopePolicy: '禁用系统功能',
    scopeShortcut: '仅屏蔽快捷键',
    restartExplorer: '重启资源管理器生效',
    restartLogon: '注销重登生效',
    restartNone: '立即生效',

    opHit: '命中',
    opMiss: '未命中',
    opCurrentVal: '当前值',

    btnDisableFeature: '启用（禁用此功能）',
    btnBlockShortcut: '屏蔽此快捷键',
    btnRestoreDefault: '停用并恢复默认',
    btnPreview: '预演',

    hintPolicy: '该项会影响系统功能本身而不只是快捷键。',
    hintRestartLogon: '需注销重登 Windows 后生效。',
    hintRestartExplorer: '需重启资源管理器即时生效。',
    hintDefault: '每次修改前会自动保留快照，可随时还原。',

    unconfiguredKeyBadge: '系统原生键（未配置专项规则）',
    unconfiguredKeyDesc: '此快捷键没有独立的专项配置规则，上方展示的是对当前账户注册表的只读检测结果。如需整体屏蔽所有 Win 组合键，可在左侧选择 NoWinKeys。',
    scanReasonsTitle: '检测依据',
    noBlockReasons: '未检测到屏蔽配置，当前系统快捷键处于生效中。',
    emptyListText: '没有匹配的快捷键条目',
    unnamedKey: '系统快捷键',

    snapshotsTitle: '可回滚快照',
    snapshotsSub: '每次变更前自动记录原注册表值与存在性；回滚前也会先拍一份安全快照。',
    snapshotUnit: (n) => `${n} 份`,
    noSnapshots: '尚无快照记录，执行一次启用或停用后会自动生成',
    restoreSnapshotBtn: '还原此快照',

    journalTitle: '操作账本（最近 30 条）',
    journalSub: '只追加记录在 journal.jsonl 中，完整记录时间、快照与报错。',
    noJournal: '尚无账本记录',
    journalUndo: '回滚',
    journalApply: '变更',
    journalSnapLabel: '快照',
    journalErrLabel: '错误：',

    settingsTitle: '设置',
    settingsSub: '调整界面显示语言与外观主题，偏好设置会自动保存。',
    langSectionTitle: '界面语言',
    langSectionSub: '切换后立即生效，无需重启程序。',
    themeSectionTitle: '外观主题',
    themeSectionSub: '选择浅色或夜间模式。',
    themeDark: '夜间模式',
    themeLight: '浅色模式',
    dataDirSettingTitle: '本地数据目录',
    dataDirSettingSub: '快照、操作账本与导出的报告存放在此位置。',

    modalCancel: '取消',
    modalConfirm: '确认执行',
    modalClose: '关闭',
    modalDone: '完成',
    confirmPolicyTitle: '确认禁用系统功能',
    confirmApplyTitle: '确认应用变更',
    confirmEnableLine: (names) => `启用：${names}`,
    confirmDisableLine: (names) => `停用（恢复）：${names}`,
    confirmPolicyWarn: '注意：所选包含系统功能级禁用项，会禁用对应功能或策略本身。',
    confirmSnapNote: '修改前会自动保存快照，可随时还原。',
    confirmRestartNote: '如需生效，操作后将重启资源管理器。',

    confirmUndoTitle: '还原快照确认',
    confirmUndoAsk: (id) => `确定将注册表还原到快照 ${id} 吗？`,
    confirmUndoNote: '系统会先额外保存一份当前状态快照，再写回或删除目标注册表值。',
    confirmUndoRestart: '如需生效，还原后将重启资源管理器。',

    confirmAdminTitle: '管理员权限重启',
    confirmAdminLine1: '修改 Policies\\ 下的受保护策略键可能需要管理员权限。',
    confirmAdminLine2: '点击确认后将弹出 Windows UAC 授权提示，并以管理员身份重启本程序。',

    doctorTitle: '环境自检结果',
    noDoctorItems: '暂无检查项',

    reportTitle: '生成状态报告',
    reportBody: '将基于当前实时注册表与操作账本导出离线 HTML 报告到数据目录。',
    reportOnlyFile: '仅生成文件',
    reportAndOpen: '生成并用浏览器打开',

    previewTitle: '预演注册表差异',
    actionResultTitle: '操作结果',
    actionDetailTitle: '操作详情',
    undoResultTitle: '快照还原结果',
    undoDetailTitle: '还原详情',
    actionDryOk: '预演完成，未写入任何注册表项。',
    actionOk: '操作已完成。',
    actionPartialErr: '操作出现错误，部分项目未生效。',
    actionSnapSaved: (id) => `已保存快照：${id}`,
    actionExplorerRestarted: '已自动重启资源管理器',
    actionLogonRequired: '需要注销并重新登录生效',
    actionErrorTitle: '错误信息',

    toastSaved: (id) => `已完成变更（快照 ${id}）`,
    toastNoChanges: '当前已处于目标状态，无实际改动',
    toastUndone: (id) => `已还原快照 ${id}`,
    toastRefreshed: '状态已刷新',
    toastReportSaved: (path) => `报告已生成：${path}`,
    toastFailed: (err) => `操作失败：${err}`,
    toastDetailBtn: '详情',
  },

  en: {
    appTitle: 'winhotkeyctl',
    adminBadge: 'Admin',
    userBadge: 'Standard User',
    adminRestartBtn: 'Run as Admin',
    disabledHotkeysPrefix: 'DisabledHotkeys',
    emptyValue: '<empty>',
    notSetValue: '<not set>',
    dataDirPrefix: 'Data dir: ',
    connectingText: 'Connecting to local registry engine…',

    tabMods: 'Shortcuts',
    tabHistory: 'History',
    tabSettings: 'Settings',

    doctorBtn: 'Doctor',
    reportBtn: 'Report',
    refreshBtn: 'Refresh',

    scanGlobalNoWin: 'Global NoWinKeys',
    scanNoWinOn: 'Enabled',
    scanNoWinOff: 'Disabled',
    scanNoWinUnknown: 'Unreadable',
    scanSummaryLabel: 'Live Status',
    scanBtn: 'Re-scan',
    scanWarnTitle: 'Scan Warnings',

    searchPlaceholder: 'Search hotkey, name, ID, or description (Ctrl+F)…',
    clearSearchLabel: 'Clear search',
    filterAll: 'All',
    filterBlocked: 'Blocked',
    filterActive: 'Active',
    filterPolicy: 'System Feature',
    filterAZ: 'A–Z Keys',

    restartCheckLabel: 'Restart Explorer automatically if needed',
    selectionHint: 'Check items on the left for batch actions',
    selectedCount: (n) => `${n} selected`,
    selectAll: 'Select All',
    cancelSelect: 'Clear',
    previewBatch: 'Preview Diff',
    enableBatch: 'Enable Selected',
    disableBatch: 'Disable Selected',

    emptyDetailHint: 'Select a shortcut on the left to inspect its live status or edit configuration',
    detailSectionDesc: 'Description',
    detailSectionOps: 'Live Detection & Registry State',
    detailSectionTouch: 'Last Change',
    detailSectionDocs: 'References',
    noDocs: 'No reference links',

    statusBlocked: 'Blocked',
    statusRestricted: 'Policy Restricted',
    statusPartial: 'Partial',
    statusActive: 'Active',
    statusUnknown: 'Unknown',

    scopePolicy: 'Disables System Feature',
    scopeShortcut: 'Shortcut Block Only',
    restartExplorer: 'Restart Explorer to apply',
    restartLogon: 'Sign out & back in to apply',
    restartNone: 'Applies immediately',

    opHit: 'Match',
    opMiss: 'Default',
    opCurrentVal: 'Current',

    btnDisableFeature: 'Enable (Disable Feature)',
    btnBlockShortcut: 'Block This Shortcut',
    btnRestoreDefault: 'Disable & Restore Default',
    btnPreview: 'Preview',

    hintPolicy: 'This option disables a Windows feature or global policy, not just the key combination.',
    hintRestartLogon: 'Requires signing out and back in to Windows to take effect.',
    hintRestartExplorer: 'Requires restarting Explorer to take effect immediately.',
    hintDefault: 'A registry snapshot is saved automatically before every change.',

    unconfiguredKeyBadge: 'Built-in Windows Key (No Dedicated Rule)',
    unconfiguredKeyDesc: 'There is no dedicated rule file for this shortcut. Above is the read-only registry detection result for the current user. To block all Win+letter shortcuts globally, select NoWinKeys on the left.',
    scanReasonsTitle: 'Detection Basis',
    noBlockReasons: 'No blocking rules detected; this shortcut is currently active.',
    emptyListText: 'No matching shortcuts found',
    unnamedKey: 'Windows Shortcut',

    snapshotsTitle: 'Rollback Snapshots',
    snapshotsSub: 'Original registry values and existence flags are captured before every change; restoring also creates a safety backup.',
    snapshotUnit: (n) => `${n}`,
    noSnapshots: 'No snapshots yet. One will be created automatically on your first change.',
    restoreSnapshotBtn: 'Restore Snapshot',

    journalTitle: 'Audit Journal (Latest 30)',
    journalSub: 'Append-only log in journal.jsonl recording timestamps, snapshots, and errors.',
    noJournal: 'No journal entries yet',
    journalUndo: 'Undo',
    journalApply: 'Apply',
    journalSnapLabel: 'Snapshot',
    journalErrLabel: 'Errors: ',

    settingsTitle: 'Settings',
    settingsSub: 'Choose interface language and appearance theme; preferences are saved automatically.',
    langSectionTitle: 'Interface Language',
    langSectionSub: 'Switches immediately without restarting the app.',
    themeSectionTitle: 'Appearance',
    themeSectionSub: 'Choose between dark and light themes.',
    themeDark: 'Dark Mode',
    themeLight: 'Light Mode',
    dataDirSettingTitle: 'Local Data Directory',
    dataDirSettingSub: 'Snapshots, audit journal, and exported reports are stored here.',

    modalCancel: 'Cancel',
    modalConfirm: 'Confirm',
    modalClose: 'Close',
    modalDone: 'Done',
    confirmPolicyTitle: 'Confirm Disabling System Feature',
    confirmApplyTitle: 'Confirm Changes',
    confirmEnableLine: (names) => `Enable: ${names}`,
    confirmDisableLine: (names) => `Disable (Restore): ${names}`,
    confirmPolicyWarn: 'Note: Selection includes system-feature rules that disable the underlying feature or policy itself.',
    confirmSnapNote: 'A snapshot will be saved automatically before modifying the registry.',
    confirmRestartNote: 'Explorer will be restarted if required for changes to take effect.',

    confirmUndoTitle: 'Restore Snapshot',
    confirmUndoAsk: (id) => `Restore registry values from snapshot ${id}?`,
    confirmUndoNote: 'A backup snapshot of the current state will be saved first before restoring or deleting values.',
    confirmUndoRestart: 'Explorer will be restarted if required.',

    confirmAdminTitle: 'Restart as Administrator',
    confirmAdminLine1: 'Modifying protected Policies\\ registry keys may require administrator privileges.',
    confirmAdminLine2: 'Confirming will trigger the Windows UAC prompt and relaunch winhotkeyctl elevated.',

    doctorTitle: 'Environment Doctor',
    noDoctorItems: 'No diagnostic items returned',

    reportTitle: 'Generate HTML Report',
    reportBody: 'Exports an offline HTML status report from the live registry and journal into your data directory.',
    reportOnlyFile: 'Save File Only',
    reportAndOpen: 'Save & Open in Browser',

    previewTitle: 'Preview Registry Diff',
    actionResultTitle: 'Operation Result',
    actionDetailTitle: 'Operation Details',
    undoResultTitle: 'Snapshot Restore Result',
    undoDetailTitle: 'Restore Details',
    actionDryOk: 'Preview finished; no registry values were modified.',
    actionOk: 'Completed successfully.',
    actionPartialErr: 'Completed with errors; some items did not apply.',
    actionSnapSaved: (id) => `Snapshot saved: ${id}`,
    actionExplorerRestarted: 'Explorer restarted',
    actionLogonRequired: 'Sign out and back in to take full effect',
    actionErrorTitle: 'Errors',

    toastSaved: (id) => `Changes applied (Snapshot ${id})`,
    toastNoChanges: 'Already in target state; no changes needed',
    toastUndone: (id) => `Restored snapshot ${id}`,
    toastRefreshed: 'Status refreshed',
    toastReportSaved: (path) => `Report saved: ${path}`,
    toastFailed: (err) => `Action failed: ${err}`,
    toastDetailBtn: 'Details',
  },
}

export const modEnTranslations: Record<string, ModTranslation> = {
  'no-win-keys': {
    keyLabel: 'NoWinKeys',
    title: 'Disable All Win Shortcuts',
    desc: 'Disable all Win+key shortcuts (NoWinKeys=1). Disables every Win+letter shortcut and overrides individual Win key settings below.',
  },
  'prtscn-snipping': {
    keyLabel: 'PrtScn',
    title: 'Print Screen Snipping',
    desc: 'Disable Print Screen from launching the Snipping Tool overlay (PrintScreenKeyForSnippingEnabled=0); restores traditional Print Screen behavior while keeping Snipping Tool working.',
  },
  'win-a-action': {
    title: 'Quick Settings / Action Center',
    desc: 'Opens Quick Settings (Windows 11) or Action Center (Windows 10)',
  },
  'win-alt-g-gamedvr': {
    keyLabel: 'Win+Alt+G/R',
    title: 'Game Capture (GameDVR)',
    desc: 'Disable Windows GameDVR capture and background recording (AppCaptureEnabled=0, GameDVR_Enabled=0); disables Win+Alt+G and Win+Alt+R.',
  },
  'win-b-tray': {
    title: 'System Tray Focus',
    desc: 'Moves focus to the taskbar notification area',
  },
  'win-c-copilot': {
    title: 'Copilot',
    desc: 'Disable Windows Copilot (TurnOffWindowsCopilot=1), making Win+C inactive.',
  },
  'win-ctrl-c-colorfilter': {
    keyLabel: 'Win+Ctrl+C',
    title: 'Color Filters Hotkey',
    desc: 'Disable the Win+Ctrl+C shortcut for toggling Color Filters (HotkeyEnabled=0); Color Filters can still be toggled manually in Settings.',
  },
  'win-ctrl-enter-narrator': {
    keyLabel: 'Win+Ctrl+Enter',
    title: 'Narrator Hotkey',
    desc: 'Disable the Win+Ctrl+Enter shortcut for launching Narrator (WinEnterLaunchEnabled=0); Narrator can still be enabled manually in Settings.',
  },
  'win-d-desktop': {
    title: 'Show Desktop',
    desc: 'Minimizes or restores all windows (show/hide desktop)',
  },
  'win-e-explorer': {
    title: 'File Explorer',
    desc: 'Opens File Explorer',
  },
  'win-f-feedback': {
    title: 'Feedback Hub',
    desc: 'Opens Windows Feedback Hub and takes a screenshot',
  },
  'win-g-gamebar': {
    title: 'Xbox Game Bar',
    desc: 'Disable Xbox Game Bar (AllowGameBar=0); disables Win+G, the in-game overlay, and capture panel.',
  },
  'win-h-voice': {
    title: 'Voice Typing',
    desc: 'Opens Windows voice typing',
  },
  'win-i-settings': {
    title: 'Windows Settings',
    desc: 'Opens the Windows Settings window',
  },
  'win-k-cast': {
    title: 'Wireless Cast',
    desc: 'Opens the Cast to wireless display panel',
  },
  'win-l-lock': {
    title: 'Lock Screen',
    desc: 'Disable the system Lock Screen feature (DisableLockWorkstation=1); also removes the Lock option from the Start menu.',
  },
  'win-m-minimize': {
    title: 'Minimize All Windows',
    desc: 'Minimizes all open windows',
  },
  'win-n-notification': {
    title: 'Notifications & Calendar',
    desc: 'Opens the Notification Center and Calendar',
  },
  'win-o-rotation': {
    title: 'Rotation Lock',
    desc: 'Locks screen orientation',
  },
  'win-office-key': {
    keyLabel: 'Win+Office',
    title: 'Office Key Shortcut',
    desc: 'Disable Win+Ctrl+Shift+Alt from opening Microsoft 365 / Office (redirects ms-officeapp default command to rundll32); ms-officeapp: links will also stop launching Office.',
  },
  'win-p-project': {
    title: 'Project / Display Mode',
    desc: 'Opens the Project panel (PC screen only / Duplicate / Extend)',
  },
  'win-plus-magnifier': {
    keyLabel: 'Win++',
    title: 'Magnifier Hotkey',
    desc: 'Disable the Win++ / Win+= shortcut for opening Magnifier (ShortcutKeyEnabled=0); Magnifier can still be launched manually in Settings.',
  },
  'win-q-search': {
    title: 'Quick Search',
    desc: 'Opens the Windows Search panel (similar to Win+S)',
  },
  'win-r-run': {
    title: 'Run Dialog',
    desc: 'Block the Win+R shortcut for opening the Run dialog',
  },
  'win-s-search': {
    title: 'Windows Search',
    desc: 'Opens the Windows Search panel',
  },
  'win-shift-s-snipping': {
    keyLabel: 'Win+Shift+S',
    title: 'Snipping Tool',
    desc: 'Disable the built-in Windows Snipping Tool (DisableSnippingTool=1), blocking Win+Shift+S as well as opening Snipping Tool manually (high-impact policy).',
  },
  'win-t-taskbar': {
    title: 'Taskbar Focus Cycle',
    desc: 'Cycles focus through taskbar icons',
  },
  'win-u-accessibility': {
    title: 'Accessibility Settings',
    desc: 'Opens Windows Accessibility (Ease of Access) settings',
  },
  'win-v-clipboard': {
    title: 'Clipboard History',
    desc: 'Disable the system Clipboard History feature (EnableClipboardHistory=0), making Win+V inactive.',
  },
  'win-w-widgets': {
    title: 'Widgets',
    desc: 'Opens the Widgets board (left side of taskbar)',
  },
  'win-x-quicklink': {
    title: 'Quick Link Menu',
    desc: 'Opens the Power User menu (same as right-clicking Start)',
  },
  'win-z-snap': {
    title: 'Snap Layouts',
    desc: 'Opens window Snap Layouts',
  },
}

export function translateScanReason(reason: string, lang: Lang): string {
  if (lang === 'zh-CN') return reason
  const dhMatch = reason.match(/^DisabledHotkeys 含字母 ([A-Z])$/)
  if (dhMatch) return `DisabledHotkeys contains '${dhMatch[1]}'`
  if (reason === '无法读取 DisabledHotkeys') return 'Unable to read DisabledHotkeys'
  if (reason === 'NoWinKeys 已配置；此组合是否受影响取决于 Windows') {
    return 'NoWinKeys is enabled; whether this key is affected depends on Windows'
  }
  if (reason === '无法读取 NoWinKeys') return 'Unable to read NoWinKeys'
  if (reason === 'Copilot 关闭策略已配置') return 'Copilot disable policy is set'
  if (reason === 'Game Bar 设置为不允许') return 'Game Bar is set to disabled'
  if (reason === '锁定工作站策略已配置禁用锁屏') return 'Lock Workstation policy is set to disabled'
  if (reason === '剪贴板历史设置为关闭') return 'Clipboard History is set to disabled'
  if (reason.startsWith('无法读取 ')) return `Unable to read ${reason.slice(5)}`
  return reason
}

export function translateLiveValue(val: string, lang: Lang): string {
  if (lang === 'en' && val === '<缺省>') return '<not set>'
  return val
}

export function translateOpDetail(detail: string, lang: Lang): string {
  if (lang === 'en') {
    return detail.replace('DisabledHotkeys ~= ', 'DisabledHotkeys contains ')
  }
  return detail
}

export function translateDoctorItem(name: string, detail: string, lang: Lang): { name: string; detail: string } {
  if (lang === 'en') return { name, detail }

  const nameMap: Record<string, string> = {
    'Operating system': '操作系统',
    'Elevation': '当前权限',
    'DisabledHotkeys': 'DisabledHotkeys 键值',
    'Data directory': '本地数据目录',
  }
  const localizedName = nameMap[name] ?? name

  let localizedDetail = detail
  if (detail === 'Not elevated. Most HKCU settings do not need administrator access.') {
    localizedDetail = '当前为普通权限，绝大多数 HKCU 设置无需管理员权限。'
  } else if (detail === 'Running with an elevated token.') {
    localizedDetail = '当前已使用管理员权限运行。'
  } else if (detail === 'Value is not set.') {
    localizedDetail = '尚未设置。'
  } else if (detail.startsWith('Current value: ')) {
    localizedDetail = `当前值：${detail.slice('Current value: '.length)}`
  } else if (detail.startsWith('Expected String or ExpandString, found ')) {
    localizedDetail = `预期类型为 String 或 ExpandString，实际为 ${detail.slice('Expected String or ExpandString, found '.length)}`
  } else if (detail === 'Registry store is unavailable.') {
    localizedDetail = '注册表存储不可用。'
  }

  return { name: localizedName, detail: localizedDetail }
}
