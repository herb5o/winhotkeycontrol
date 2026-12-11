import assert from 'node:assert/strict'
import test from 'node:test'
import { resolveModStatus, resolveScanStatus } from './shortcutDetection.ts'

test('rules without an A–Z scan use their registry comparison instead of Unknown', () => {
  assert.equal(resolveModStatus(null, 'disabled'), 'rule-unmatched')
  assert.equal(resolveModStatus(null, 'enabled'), 'rule-matched')
  assert.equal(resolveModStatus(null, 'partial'), 'rule-partial')
  assert.equal(resolveModStatus(null, 'unknown'), 'rule-unreadable')
})

test('an existing A–Z result takes precedence over the rule comparison', () => {
  assert.equal(resolveModStatus({ status: 'blocked' }, 'disabled'), 'blocked')
  assert.equal(resolveModStatus({ status: 'restricted' }, 'disabled'), 'restricted')
  assert.equal(resolveModStatus({ status: 'clear' }, 'enabled'), 'active')
  assert.equal(resolveModStatus({ status: 'unknown' }, 'enabled'), 'unknown')
  assert.equal(resolveScanStatus({ status: 'unexpected' }), 'unknown')
})
