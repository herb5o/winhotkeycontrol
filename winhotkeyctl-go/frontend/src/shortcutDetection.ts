type ScanStatus = 'blocked' | 'restricted' | 'active' | 'unknown'
type RuleStatus = 'rule-matched' | 'rule-partial' | 'rule-unmatched' | 'rule-unreadable'
export type DetectionStatus = ScanStatus | RuleStatus

export function resolveScanStatus(scan: { status: string }): ScanStatus {
  switch (scan.status) {
    case 'blocked': return 'blocked'
    case 'restricted': return 'restricted'
    case 'clear': return 'active'
    default: return 'unknown'
  }
}

// No scan row means no A–Z result for this item, not a failed registry read.
// Rule matches describe registry configuration, not actual keypress behavior.
export function resolveModStatus(scan: { status: string } | null, ruleStatus: string): DetectionStatus {
  if (scan) return resolveScanStatus(scan)
  switch (ruleStatus) {
    case 'enabled': return 'rule-matched'
    case 'partial': return 'rule-partial'
    case 'disabled': return 'rule-unmatched'
    default: return 'rule-unreadable'
  }
}
