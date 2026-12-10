import type { Lang } from './i18n'

interface Notice {
  code: string
  args?: string[]
  detail?: string
}

// Keep these templates aligned with the operation codes emitted by Go.
// Empty before/after arguments denote missing registry values, not empty strings.
const templates = {
  original_value_unverified: ['{0}：找不到可核验的原值，已保留当前设置。', '{0}: no verified original value; current setting kept.'],
  no_changes: ['无实际改动。', 'No changes were made.'],
  value_diff: ['{0}：{1} → {2}', '{0}: {1} → {2}'],
  pending_write_skipped: ['已跳过未确认的写入：{0}', 'Skipped an unconfirmed write: {0}'],
  snapshot_saved: ['已保存快照 {0}。', 'Snapshot {0} saved.'],
  value_written: ['{0} → {1}', '{0} → {1}'],
  logon_required: ['部分设置需注销后重新登录才会生效。', 'Sign out and back in to apply some changes.'],
  explorer_restarted: ['已重启资源管理器。', 'File Explorer restarted.'],
  explorer_restart_required: ['部分设置需重启资源管理器或重新登录才会生效。', 'Restart File Explorer or sign out and back in to apply some changes.'],
  invalid_request: ['无法执行所选操作。', 'The selected operation is not valid.'],
  registry_read_failed: ['无法读取注册表值：{0}', 'Could not read registry value: {0}'],
  registry_write_failed: ['无法写入注册表值：{0}', 'Could not write registry value: {0}'],
  registry_access_denied: ['没有权限访问注册表值：{0}', 'Access denied for registry value: {0}'],
  invalid_registry_value: ['注册表值的格式不受支持：{0}', 'Unsupported registry value format: {0}'],
  history_check_failed: ['无法核验写入历史，未更改设置。', 'Could not verify write history. No settings were changed.'],
  invalid_original_value: ['无法读取有效的原值：{0}', 'The original value is invalid: {0}'],
  snapshot_list_failed: ['无法读取快照列表。', 'Could not list snapshots.'],
  no_confirmed_snapshots: ['没有可还原的快照。', 'There are no confirmed snapshots to restore.'],
  snapshot_load_failed: ['无法读取快照 {0}。', 'Could not load snapshot {0}.'],
  snapshot_profile_mismatch: ['无法确认快照 {0} 属于当前 Windows 用户，未执行回滚。', 'Snapshot {0} could not be verified for the current Windows user. Nothing was restored.'],
  snapshot_unverified: ['快照 {0} 没有可核验的写入记录，未执行回滚。', 'Snapshot {0} has no verifiable write record. Nothing was restored.'],
  snapshot_invalid_address: ['快照 {0} 包含无效或重复的注册表地址：{1}', 'Snapshot {0} contains an invalid or duplicate registry address: {1}'],
  snapshot_invalid_value: ['快照 {1} 中的注册表值无效：{0}', 'Snapshot {1} contains an invalid registry value: {0}'],
  rollback_conflict: ['{0}：当前值为 {1}，快照写入时为 {2}；已保留当前设置。', '{0}: current value is {1}, but the snapshot wrote {2}. The current setting was kept.'],
  rollback_newer_write: ['{0}：快照已不是当前写入记录，已保留较新的设置。', '{0}: the snapshot no longer matches the current write record. The newer setting was kept.'],
  profile_unavailable: ['无法识别当前 Windows 用户，已取消写入。', 'Could not identify the current Windows user. The write was cancelled.'],
  snapshot_save_failed: ['无法保存快照，未更改设置。', 'Could not save a snapshot. No settings were changed.'],
  value_changed_before_write: ['{0}：值在写入前已改变，已保留当前设置。', '{0}: the value changed before the write. The current setting was kept.'],
  snapshot_update_failed: ['无法记录快照 {0} 的写入结果，已停止后续变更。', 'Could not record the outcome for snapshot {0}. Remaining changes were halted.'],
  explorer_restart_failed: ['无法重启资源管理器。', 'Could not restart File Explorer.'],
  journal_write_failed: ['无法写入操作账本。', 'Could not write to the operation journal.'],
  operation_lock_failed: ['无法锁定操作所需的数据文件。', 'Could not lock the data files needed for this operation.'],
  operation_busy: ['另一个 winhotkeyctl 窗口正在操作，请稍后重试。', 'Another winhotkeyctl window is making changes. Try again shortly.'],
  already_admin: ['程序已以管理员身份运行。', 'The app is already running as administrator.'],
  admin_restart_failed: ['未能以管理员身份重启。', 'Could not restart as administrator.'],
} satisfies Record<string, [string, string]>

export function formatActionNotice(notice: Notice, lang: Lang): string {
  const { code, args = [], detail } = notice
  const en = lang === 'en'
  const missing = en ? '<not set>' : '<未设置>'
  let message: string
  if (Object.hasOwn(templates, code)) {
    const template = templates[code as keyof typeof templates][en ? 1 : 0]
    message = template.replace(/\{(\d+)\}/g, (_, index: string) => {
      const n = Number(index)
      const isValue = n > 0 && (code === 'value_diff' || code === 'value_written' || code === 'rollback_conflict')
      return isValue && args[n] === '' ? missing : (args[n] ?? '—')
    })
  } else {
    message = en ? `Operation message (${code})` : `操作提示（${code}）`
    if (args.length) message += `: ${args.join(' · ')}`
  }
  return detail ? `${message} — ${detail}` : message
}
