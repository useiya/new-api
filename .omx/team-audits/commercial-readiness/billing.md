# BILLING Lane — Commercial Readiness Audit

## Verdict

**BLOCKER** for public paid launch.

The focused happy-path/idempotency tests for current billing code pass, but the release tree still has **silent/unobservable accounting inconsistency risks** in split commits, async refunds/settlement, and mutable billing configuration. These are P1 launch blockers under the approved hard gates because they can leave wallet/subscription/token/log state divergent without a searchable reconciliation/manual-repair workflow.

## Scope and release-tree binding

- Lane: worker-2 BILLING.
- Release manifest: `.omx/team-audits/commercial-readiness/release-tree-manifest.md`, HEAD `9b9b19e9d2b42d1ddeaf72ba8b41c692c8d1caab`.
- Current re-check in `/Users/libo/Work/projects/code/tools/new-api-team-audit-worktree` showed a clean checkout (`git status --short --untracked-files=all` count `0`), while the manifest records a dirty release tree. This report is bound to the manifest HEAD and available source; the dirty-tree mismatch is listed as a gap.
- Read before expression-billing review: `pkg/billingexpr/expr.md`.

## P0 findings

None confirmed in this lane.

## P1 findings

### P1-1 — Split funding/token settlement can commit one ledger and fail the other without durable reconciliation

**Evidence**

- `service/billing_session.go:52-78`: `BillingSession.Settle` first commits the funding source via `s.funding.Settle(delta)`, sets `fundingSettled`, then adjusts token quota. If token adjustment fails, it only writes `common.SysLog(...)`, marks `settled = true`, and returns `tokenErr`.
- `service/quota.go:406-440`: legacy `PostConsumeQuota` adjusts wallet/subscription funding first, then token quota. If token quota update fails, the funding change has already committed and the function returns an error with no rollback/retry record.
- `service/billing.go:57-59` and `service/text_quota.go:373-375`: settlement errors are logged but consume log creation continues afterward in text quota flow.
- `model/token.go:375-421`: token quota changes may be asynchronous Redis updates and/or in-memory batch records before DB persistence.
- `model/utils.go:69-112`: batch updater swaps pending maps out before DB writes; DB failures are only `SysLog` and failed entries are not re-queued.
- `main.go:142-145`: `BATCH_UPDATE_ENABLED=true` enables this deferred accounting path.

**Risk**

A request can settle wallet/subscription funds while token quota fails, or a batch flush can drop quota deltas after removing them from memory. That produces silent divergence between user quota, token quota, used quota, request count, channel used quota, and logs. `SysLog` is not a durable reconciliation queue and does not provide searchable repair state for individual request/task IDs.

**Fix direction**

- Make settlement atomic per request where possible: commit funding + token + used/channel stats + consume log in one DB transaction for DB-backed ledgers.
- For Redis/batch paths, persist a durable accounting journal/outbox row with request/task ID, source ledger, target ledger, delta, status, and retry count before applying changes.
- On partial failure, do not mark the billing session fully settled; mark `needs_reconciliation` and expose/admin-search it.
- Re-queue failed batch entries or write them to a durable failed-batch table instead of dropping swapped maps.

**Validation to prove fixed**

- Add tests that force `DecreaseTokenQuota` / `IncreaseTokenQuota` failure after funding success and assert a durable reconciliation record exists and no false success is logged.
- Add tests that simulate `updateUserQuotaUsedQuotaAndRequestCount` / `increaseTokenQuota` failure under `BatchUpdateEnabled` and assert failed deltas are retained/retried.
- Run: `BATCH_UPDATE_ENABLED=true go test ./service ./model -run 'Settlement|Batch|Reconcile|TokenQuota'`.

### P1-2 — Async task billing updates funding before token and logs while token failures are warning-only

**Evidence**

- `service/task_billing.go:87-96`: `taskAdjustFunding` commits wallet/subscription delta.
- `service/task_billing.go:98-116`: `taskAdjustTokenQuota` resolves the token and logs a warning on failure; it does not return an error to the caller.
- `service/task_billing.go:152-181`: `RefundTaskQuota` refunds funding first, then calls warning-only token adjustment, then records a refund log.
- `service/task_billing.go:187-245`: `RecalculateTaskQuota` commits funding, calls warning-only token adjustment, mutates `task.Quota`, and records a consume/refund log.
- `service/task_polling.go:543-560`: successful task completion settles via adaptor or token recalculation; per-call billing skips adjustment.
- `service/task_billing_test.go:486-684`: tests cover CAS/refund/per-call paths but not token adjustment failure after funding success.

**Risk**

Task completion/refund can produce a user/subscription ledger change and a billing log even when token quota did not change. This is exactly the kind of silent internal accounting inconsistency the launch gates reject. Existing tests prove some CAS/idempotency behavior but not partial ledger failure observability.

**Fix direction**

- Make `taskAdjustTokenQuota` return an error and propagate it into a durable task billing reconciliation status.
- Record task billing attempts with `task_id`, pre-consumed quota, funding delta, token delta, and per-ledger status before/after applying changes.
- Do not emit a normal refund/consume log as the sole record when one ledger failed; emit an explicit reconciliation/alert log.

**Validation to prove fixed**

- Add service tests that delete/disable the token before task refund/recalculate and assert: funding outcome is consistent, token failure is recorded durably, and admin can search by `task_id`.
- Run: `go test ./service -run 'Test.*Task.*Token.*Failure|TestCASGuarded|TestRecalculate'`.

### P1-3 — Invalid TopupGroupRatio update can clear in-memory billing ratios and persist invalid config

**Evidence**

- `common/topup-ratio.go:25-29`: `UpdateTopupGroupRatioByJSONString` locks, replaces `topupGroupRatio` with an empty map, then unmarshals into it. If unmarshal fails, the empty map remains.
- `model/option.go:205-218`: `UpdateOption` saves the option to DB before calling `updateOptionMap`.
- `model/option.go:465-466`: `TopupGroupRatio` update dispatches to `common.UpdateTopupGroupRatioByJSONString(value)`.
- `common/topup-ratio.go:32-40`: missing group ratio logs `SysError` and falls back to `1`.
- `controller/topup.go:149-176`, `controller/topup_stripe.go:397-415`, `controller/topup_waffo.go:77-92`, and `controller/topup_waffo_pancake.go:53-74`: top-up payment amount calculations depend on `GetTopupGroupRatio`.

**Risk**

A malformed admin option can both persist invalid JSON and empty the in-memory ratio table. Subsequent payment amount quotes fall back to ratio `1`, silently under/overcharging relative to configured group pricing until reload/repair.

**Fix direction**

- Unmarshal into a temporary map and validate required/default groups and finite non-negative ratios before swapping under lock.
- Validate `TopupGroupRatio` before DB save, or wrap DB save + in-memory update in a rollback-safe path.
- Add explicit admin error and audit log when rejected; never mutate existing in-memory ratio on parse failure.

**Validation to prove fixed**

- Add `common` or `model` test: set a known ratio map, call `UpdateOption("TopupGroupRatio", "{")`, assert the function returns error, DB value is unchanged/rolled back, and `GetTopupGroupRatio("vip")` retains the previous value.
- Run: `go test ./common ./model -run 'TopupGroupRatio|UpdateOption'`.

### P1-4 — Legacy video/Midjourney task billing bypasses unified task billing semantics

**Evidence**

- `controller/task_video.go:152-240`: legacy video polling recalculates token billing inline with direct `model.DecreaseUserQuota` / `IncreaseUserQuota` and `RecordLog`, not `service.RecalculateTaskQuota` / `RecordTaskBillingLog`.
- `controller/task_video.go:264-276`: failure refund uses `task.Update()` (not CAS `UpdateWithStatus`) and direct `IncreaseUserQuota`; it does not adjust token quota.
- `controller/midjourney.go:176-195`: Midjourney failure path uses CAS for status, but refund directly increases user quota and records a task billing log without token quota adjustment.
- Unified path exists in `service/task_billing.go:150-245` and CAS tests in `service/task_billing_test.go:486-684`, but these legacy paths do not call it.

**Risk**

The approved hard gate says legacy video task billing bypass must prove equivalent idempotency/refund semantics or be P0/P1. Current code has separate inline accounting paths that omit token/subscription parity and reconciliation behavior. That is at least P1 until either migrated or covered by equivalent tests.

**Fix direction**

- Route legacy video and Midjourney refund/recalculate through `RefundTaskQuota` / `RecalculateTaskQuota` with populated `TaskPrivateData` (`BillingSource`, `SubscriptionId`, `TokenId`, `BillingContext`).
- Replace non-CAS terminal update paths with `UpdateWithStatus` where multiple pollers can race.
- Add regression tests for wallet, subscription, token quota, duplicate poll, and missing-token cases for each legacy task path.

**Validation to prove fixed**

- Run new tests covering `controller/task_video.go` and `controller/midjourney.go` duplicate terminal updates and token/subscription refunds.
- Existing baseline: `go test ./service -run 'TestCASGuarded|TestRefundTaskQuota|TestRecalculate|TestSettle_PerCall'`.

## P2 findings

### P2-1 — Billing-related business code still bypasses the project JSON wrapper rule

**Evidence**

Static scan of billing-related files found direct `encoding/json` marshal/unmarshal:

- `common/topup-ratio.go:4,18,29`
- `controller/channel-billing.go:4,177,192,216,235,250,272,301,316,346,399,415`
- `model/pricing.go:4,223,267`
- Additional top-up/task files such as `controller/topup_creem.go:9,79` and legacy task model files also directly import/use `encoding/json`.

**Risk**

This violates the repository rule that business code uses `common.Marshal`/`common.Unmarshal`. It is not itself a launch blocker, but it weakens consistency and future JSON-library replacement safety.

**Fix direction**

Replace direct marshal/unmarshal calls with `common.Marshal` / `common.Unmarshal`; keep `json.RawMessage` type references only where needed.

**Validation**

- Static scan should return no direct `json.Marshal`, `json.Unmarshal`, or `json.NewDecoder` calls outside wrapper/allowed type-only files.

### P2-2 — Formatting drift in billing expression package

**Evidence**

`gofmt -l` reports:

- `pkg/billingexpr/compile.go`
- `pkg/billingexpr/run.go`

**Fix direction**

Run `gofmt -w pkg/billingexpr/compile.go pkg/billingexpr/run.go`.

## Positive evidence

- `pkg/billingexpr/expr.md` documents the expression billing contract and was read before evaluating tiered billing.
- `service/tiered_settle.go:21-88` implements p/c auto-exclusion and `len` semantics for GPT/Claude style usage.
- `service/tiered_settle_test.go:455-696` covers GPT cache, no-cache-var, image, Claude cache, audio output, ratio parity, and `len` tier-condition behavior.
- `service/text_quota_test.go:321-440` covers tiered text quota composition with tool surcharges and fallback behavior.
- `service/task_billing_test.go:486-684` covers CAS guarded task refund/settlement and per-call skip behavior for the unified task billing helper.

## Validation commands run

PASS:

```bash
go test ./pkg/billingexpr ./relay/helper ./service
# ok github.com/QuantumNous/new-api/pkg/billingexpr
# ok github.com/QuantumNous/new-api/relay/helper
# ok github.com/QuantumNous/new-api/service

go vet ./pkg/billingexpr ./relay/helper ./service
# exit 0

go test ./service -run 'TestCASGuarded|TestRefundTaskQuota|TestRecalculate|TestSettle_PerCall|TestTryTiered|TestComposeTiered'
# ok github.com/QuantumNous/new-api/service

go test ./model -run 'Test.*TopUp|Test.*Subscription|Test.*Payment|Test.*Quota|Test.*CAS'
# ok github.com/QuantumNous/new-api/model
```

FAIL / gap:

```bash
gofmt -l <billing files>
# pkg/billingexpr/compile.go
# pkg/billingexpr/run.go

go test ./...
# FAIL root package setup: main.go embeds web/classic/dist but no matching files found
# FAIL controller: TestListModelsTokenLimitIncludesTieredBillingModel DB/test-state failure
# FAIL relay/channel/claude: file-content conversion expectations
```

Static JSON wrapper scan also failed with the P2-1 files above.

## Gaps / unknowns

- The release manifest records many dirty tracked/untracked files, but the rechecked leader worktree was clean. A final readiness verdict must be re-run against the exact dirty tree or a refreshed manifest.
- No live payment gateway/webhook E2E was executed; this was source + unit-test audit only.
- No DB-fault-injection tests exist for partial commit failures in wallet/subscription/token/log paths.
- No durable reconciliation/admin repair UI/API was found for failed batch quota deltas or split ledger settlement failures.

## Subagent evidence

- Required parallel probe: verifier agent `019f0bf8-51a7-7f71-82eb-ecdadf06412b` reported no local worker diff and no changed billing files in that checkout; integrated as scope evidence.
- Additional billing-accounting probe: code-reviewer agent `019f0c02-7d64-7492-9608-a89f4f6397c4` was spawned for internal accounting/quota/log risks; it had not returned before this report was finalized, so final findings are based on direct source evidence above.
