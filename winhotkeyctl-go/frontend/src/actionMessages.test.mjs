import assert from 'node:assert/strict'
import test from 'node:test'
import { formatActionNotice } from './actionMessages.ts'

test('formats the same rollback conflict in Chinese and English', () => {
  const issue = { code: 'rollback_conflict', args: ['HKCU\\Example\\Value', '', '1 (DWord)'] }
  assert.equal(formatActionNotice(issue, 'zh-CN'), 'HKCU\\Example\\Value：当前值为 <未设置>，快照写入时为 1 (DWord)；已保留当前设置。')
  assert.equal(formatActionNotice(issue, 'en'), 'HKCU\\Example\\Value: current value is <not set>, but the snapshot wrote 1 (DWord). The current setting was kept.')
})

test('preserves the original Windows error under the translated permission notice', () => {
  const issue = { code: 'registry_access_denied', args: ['HKCU\\Example'], detail: '拒绝访问。' }
  assert.equal(formatActionNotice(issue, 'en'), 'Access denied for registry value: HKCU\\Example — 拒绝访问。')
})

test('distinguishes a missing value from an explicitly empty registry string', () => {
  const diff = { code: 'value_diff', args: ['HKCU\\Example', '', '"" (String)'] }
  assert.equal(formatActionNotice(diff, 'en'), 'HKCU\\Example: <not set> → "" (String)')
})

test('unknown message codes preserve parameters and diagnostics', () => {
  const issue = { code: 'constructor', args: ['HKCU\\Example'], detail: 'diagnostic' }
  assert.equal(formatActionNotice(issue, 'en'), 'Operation message (constructor): HKCU\\Example — diagnostic')
})
