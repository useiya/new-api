# Team Summary - Commercial Readiness Hidden-Bug Audit

Generated UTC: 2026-06-28T02:37:05Z
Team: `read-only-system-only-795b0e7a`
Mode: `$team` tmux runtime, 4 lanes, read-only source audit; reports written under `.omx/team-audits/commercial-readiness/`.
Audited tree: clean audit worktree at `/Users/libo/Work/projects/code/tools/new-api-team-audit-worktree`, HEAD `9b9b19e9d2b42d1ddeaf72ba8b41c692c8d1caab`; original dirty workspace manifest captured in `release-tree-manifest.md`.

## Overall Verdict

**NOT commercially ready.** The team found **P0 reliability/accounting blockers** plus multiple P1 security/billing/CI issues. Launch gate from the approved ralplan is not met because P0 is not zero and silent/unobservable accounting inconsistency paths remain possible.

## Lane Verdicts

- **security**: CONDITIONAL — not security-ready for commercial launch until P1 items are fixed or explicitly mitigated.** (P1=3, P2=2)
- **billing**: BLOCKER** for public paid launch. (P1=4, P2=2)
- **reliability**: BLOCKER for this lane.** Two P0 async task accounting paths can charge or retain quota without an equivalent durable pollable task/refund/settlement record. Public paid launch should wait until P0 is fixed and P1 paths have alerting plus manual reconciliation. (P0=2, P1=2, P2=2)
- **frontend-ci**: BLOCKER** for this lane. (P0=1, P1=7, P2=4)

## Highest-priority Findings

- **security**: P1-SEC-1 — Session cookie is always sent without the `Secure` flag
- **security**: P1-SEC-2 — Payment/webhook handlers log raw signatures and full request bodies
- **security**: P1-SEC-3 — Revoked/expired/exhausted API tokens can still read usage and recent logs
- **billing**: P1-1 — Split funding/token settlement can commit one ledger and fail the other without durable reconciliation
- **billing**: P1-2 — Async task billing updates funding before token and logs while token failures are warning-only
- **billing**: P1-3 — Invalid TopupGroupRatio update can clear in-memory billing ratios and persist invalid config
- **billing**: P1-4 — Legacy video/Midjourney task billing bypasses unified task billing semantics
- **reliability**: P0-1: Async task submit settles/logs before task insert; insert failure charges without a pollable task record
- **reliability**: P0-2: User-triggered realtime fetch can terminally update Gemini/Vertex tasks without refund/settlement logic
- **reliability**: P1-1: Polling failure bulk-updates can mark tasks failed without refund and without CAS
- **reliability**: P1-2: Async task settlement/refund is not transactionally tied to task quota update/logging
- **frontend-ci**: P0 — CI does not gate frontend build/lint/typecheck/tests/security before merge/release
- **frontend-ci**: P1 — Usage-log request-id filters produce list rows that stats do not match
- **frontend-ci**: P1 — Login log type exists but cannot survive URL-state validation / selection
- **frontend-ci**: P1 — Self dashboard over-range API failures collapse to blank cards
- **frontend-ci**: P1 — Subscription purchase frontend depends on non-standard success envelopes
- **frontend-ci**: P1 — Billing history swaps quota and money presentation semantics
- **frontend-ci**: P1 — Wallet mutations refresh local state but leave dashboard/auth-store balances stale

## Required Pre-launch Fix Order

1. Fix reliability P0 accounting/task durability paths first: async submit billing/log before task insert; realtime fetch terminal updates outside billing/refund handlers.
2. Add/verify searchable reconciliation/manual repair records for partial task/billing commits and failed bulk updates.
3. Fix P1 security deployment/auth risks: secure session cookie, sensitive webhook/body/signature logging, read-only token endpoints accepting invalid/exhausted tokens.
4. Fix billing config/resource issues: top-up ratio invalid JSON atomicity, JSON wrapper violations, response body close, billingexpr gofmt.
5. Stabilize frontend/CI release gates: lint/copyright/full build/test failures and missing classic dist/full-suite failures before using CI as commercial gate.

## Evidence Artifacts

- `security.md`: 193 lines, sha256 `cb91dfd81df1ec5efbbf449703adedfedfde8fff7da5a97d6e33973cbe134307`
- `billing.md`: 216 lines, sha256 `6f1ac92ea6d5e403457d048ddbacc54c2a175b2a7acdaa258d77ff27ff4f6884`
- `reliability.md`: 234 lines, sha256 `5b1f7a79e11be99c9d6c336ac0176dfeb5831cdb3c93a27db992428b6afe2ed9`
- `frontend-ci.md`: 263 lines, sha256 `f0257c037eda5e178ea696460afbd86ad87b53abf33d8184a63ed3b342601de4`
- `release-tree-manifest.md`: exact HEAD/toolchain/dirty original workspace manifest.
- Team task state reached `completed=5, in_progress=0, failed=0` before shutdown attempt.

## Notes / Gaps

- The actual OMX team was launched from a clean temporary audit worktree because the original workspace was dirty and OMX team enforces worktree isolation. Re-check any findings against the original dirty workspace before release if those uncommitted changes are intended for production.
- `frontend-ci.md` was synthesized from worker-4 task result and subsequent report update; review its command outputs before treating CI gates as fixed.
- This audit intentionally excludes legal/compliance/policy/third-party payment business risk per user scope.

