# FRONTEND-CI Lane Audit — Commercial Readiness

## Verdict

**BLOCKER** for this lane.

No P0 business-source accounting bug was proven in the frontend itself, but launch readiness is blocked because frontend/release CI is not merge-gating the checks that currently fail locally. The usage-log UI/API contract also has P1 visibility defects that can mislead operators during paid-usage reconciliation.

Release tree: `9b9b19e9d2b42d1ddeaf72ba8b41c692c8d1caab` (from `release-tree-manifest.md`).

## Findings

### P0 — CI does not gate frontend build/lint/typecheck/tests/security before merge/release

**Evidence**
- `web/default/package.json:8-18` defines `build:check`, `typecheck`, `lint`, `format:check`, `copyright:check`, `i18n:sync`, and `knip`.
- `.github/workflows/pr-check.yml:8-33` runs only PR metadata / anti-slop checks; it does not checkout/build/test the repo.
- `.github/workflows/release.yml:32-49`, `91-109`, and `149-166` build frontend assets only on tag/manual release paths and explicitly set `DISABLE_ESLINT_PLUGIN='true'`.
- `Dockerfile:7-10` builds the default frontend with `DISABLE_ESLINT_PLUGIN='true'`, so Docker release builds do not enforce ESLint.
- Local release-tree validation:
  - `cd web && bun install --frozen-lockfile` — PASS, 2841 packages installed.
  - `cd web/default && bun run typecheck` — PASS (`tsc -b`).
  - `cd web/default && bun run build:check` — PASS (`tsc -b && rsbuild build`, Rsbuild v2.0.9 built in 3.23s).
  - `cd web/default && bun test src/components/ui/dropdown-menu.test.tsx` — PASS, 2 pass / 0 fail.
  - `cd web/default && bun run format:check` — PASS.
  - `cd web/default && bun run lint` — FAIL: 105 problems (101 errors, 4 warnings), including React compiler rules such as `react-hooks/set-state-in-effect`, `react-hooks/refs`, `react-hooks/purity`, and `@tanstack/query/exhaustive-deps`.
  - `cd web/default && bun run copyright:check` — FAIL: headers need updates in 7 files.

**Risk**
Broken frontend static checks can ship unnoticed. This is a launch blocker because the repo currently has failing lint/copyright checks and release/docker paths bypass them.

**Fix direction**
Add a pull-request and pre-release workflow that runs at least:
`cd web && bun install --frozen-lockfile && cd default && bun run typecheck && bun run lint && bun run build:check && bun test && bun run copyright:check`.
Add dependency/security scanning (`bun audit`/SCA, Go vulnerability scan) or explicitly document the release security gate.

**Validation**
A PR touching frontend should fail until the local `lint` and `copyright:check` failures are fixed, then pass the full command chain above.

---

### P1 — Usage-log request-id filters produce list rows that stats do not match

**Evidence**
- The UI exposes `Request ID` and `Upstream Request ID` filters: `web/default/src/features/usage-logs/components/common-logs-filter-bar.tsx:314-329`.
- Those filters are written to URL search params: `web/default/src/features/usage-logs/lib/filter.ts:38-62`.
- The table/list API sends them as `request_id` and `upstream_request_id`: `web/default/src/features/usage-logs/lib/utils.ts:212-218`.
- Backend list queries apply both filters: `model/log.go:406-410` and `model/log.go:492-496`.
- The stats API/controller does not read those query params: `controller/log.go:98-107` and `controller/log.go:125-134`.
- `model.SumUsedQuota` has no `requestId` / `upstreamRequestId` parameters and only filters username/token/time/model/channel/group before forcing `type = LogTypeConsume`: `model/log.go:528-569`.
- The stats UI calls the stats endpoint from the same page/search state: `web/default/src/features/usage-logs/components/common-logs-stats.tsx:55-72`.

**Risk**
During a paid-usage dispute, an operator can filter to one `request_id` and see matching rows while the `Usage/RPM/TPM` aggregate still reflects a broader slice. This is an observable accounting/reconciliation mismatch.

**Fix direction**
Either remove/hide aggregate stats when request-id filters are active, or extend `GetLogsStat` / `GetLogsSelfStat` / `SumUsedQuota` to accept and apply `request_id` and `upstream_request_id` exactly like list queries.

**Validation**
Add backend tests that seed two consume logs with different request IDs and assert `/api/log?request_id=A` and `/api/log/stat?request_id=A` return matching quota/RPM/TPM for only A. Add a frontend query-building test for request-id filtered stats.

---

### P1 — Login log type exists but cannot survive URL-state validation / selection

**Evidence**
- Backend defines `LogTypeLogin = 7`: `model/log.go:58-68`.
- Frontend constants include `LOGIN: 7` and `LOG_TYPES` contains `{ value: 7, label: 'Login' }`: `web/default/src/features/usage-logs/constants.ts:53-62` and `91-100`.
- `LOG_TYPE_FILTERS` derives selectable options from all non-unknown `LOG_TYPES`, so the select renders Login: `web/default/src/features/usage-logs/constants.ts:107-115` and `web/default/src/features/usage-logs/components/common-logs-filter-bar.tsx:256-279`.
- But both the route schema and component whitelist exclude `'7'`: `web/default/src/routes/_authenticated/usage-logs/$section.tsx:27-35` and `web/default/src/features/usage-logs/components/common-logs-filter-bar.tsx:53-60`.

**Risk**
Login audit logs can display in the unfiltered table but selecting/shared-linking/reloading the Login filter collapses back to All Types. This undermines operator review of authentication/account events before launch.

**Fix direction**
Use a single exported list of log type values derived from `LOG_TYPE_FILTERS` or `LOG_TYPES`, and include `String(LOG_TYPE_ENUM.LOGIN)` in the route schema and filter-bar whitelist.

**Validation**
Add a route-search test and UI test asserting `?type=7` remains `['7']` and fetches `type=7`.

---

### P1 — Self dashboard over-range API failures collapse to blank cards

**Evidence**
- Backend rejects self dashboard ranges over one month: `controller/usedata.go:45-55`.
- Frontend can build arbitrary saved/default dashboard ranges: `web/default/src/features/dashboard/lib/filters.ts:143-168`.
- `getUserQuotaDates` calls `/api/data/self` for non-admin users: `web/default/src/features/dashboard/api.ts:30-47`.
- `LogStatCards` catches failures by setting `error=true` and rendering only `--` with the normal card description, not the backend message: `web/default/src/features/dashboard/components/models/log-stat-cards.tsx:73-85` and `135-143`.

**Risk**
A real user can see blank usage/stat cards without a clear reason. For paid SaaS, silent/ambiguous usage display failure can be mistaken for zero usage or broken billing.

**Fix direction**
Clamp non-admin ranges to <= 31 days client-side, or surface the backend error message inline/toast and preserve last-known data separately.

**Validation**
Add a test for a non-admin range > 31 days and assert a specific user-facing error instead of only `--`.

---

### P1 — Subscription purchase frontend depends on non-standard success envelopes

**Evidence**
- Standard `common.ApiSuccess` returns `{ success: true, message: '', data }`: `common/gin.go:213-218`.
- Wallet payment helpers normalize success by accepting `success === true || message === 'success'`: `web/default/src/features/wallet/api.ts:47-52`, used in `web/default/src/features/wallet/hooks/use-payment.ts:97-116`.
- Subscription purchase flows check `res.message === 'success'` in provider branches (architect probe evidence: `web/default/src/features/subscriptions/components/dialogs/subscription-purchase-dialog.tsx:118-129`, `140-151`, `164-174`, `193-221`).
- Provider controllers manually return `message: 'success'` instead of the standard envelope, e.g. `controller/subscription_payment_creem.go:129-135`, `controller/subscription_payment_epay.go:115`, and `controller/subscription_payment_waffo_pancake.go:119-128`. Balance pay uses standard `ApiSuccess` per architect probe (`controller/subscription.go:112-116`).

**Risk**
A future payment handler normalized to `ApiSuccess` can look successful at the API layer but fail in the subscription UI because `message` is empty. That is a commercial checkout-path fragility.

**Fix direction**
Normalize subscription frontend success checks to a shared `isApiSuccess` helper and provider-specific required data fields, or standardize backend subscription payment envelopes.

**Validation**
Mock all subscription payment branches with `{ success: true, message: '', data: ... }` and `{ message: 'success', data: ... }` and assert both work where intended.

---

### P1 — Billing history swaps quota and money presentation semantics

**Evidence**
- `TopupRecord.amount` is documented as top-up quota, while `TopupRecord.money` is the actual payment amount: `web/default/src/features/wallet/types.ts:255-267`.
- The billing history dialog renders `record.amount` through `formatCurrencyFromUSD(...)` under `Amount`: `web/default/src/features/wallet/components/dialogs/billing-history-dialog.tsx:238-248`.
- The same dialog renders `record.money` via `formatNumber(...)` under `Payment`: `web/default/src/features/wallet/components/dialogs/billing-history-dialog.tsx:250-256`.

**Risk**
Users/admins can read credited quota as money and actual cash as a unitless number, which can mislead payment reconciliation and support review.

**Fix direction**
Render `money` with the configured currency formatter and render `amount` with quota/token formatting. Rename labels if needed (for example, `Paid` vs `Credited quota`).

**Validation**
Add a billing-history component test for a record with distinct `amount` and `money` values and assert currency appears only for `money` while quota formatting appears for `amount`.

---

### P1 — Wallet mutations refresh local state but leave dashboard/auth-store balances stale

**Evidence**
- Wallet owns its own local `user` state and refreshes it with `getSelf()`: `web/default/src/features/wallet/index.tsx:61-62` and `107-123`.
- Wallet refreshes only that local state after payment/redemption/transfer actions: `web/default/src/features/wallet/index.tsx:193-206` and `211-233`.
- Dashboard summary cards read the auth store user instead: `web/default/src/features/dashboard/components/overview/summary-cards.tsx:137-145`.

**Risk**
After a top-up/redemption/transfer, the wallet can show the new quota while the dashboard continues showing stale balance/request counters until a separate auth-store refresh. For paid launch, that inconsistency undermines user trust in balance state.

**Fix direction**
Use one canonical user query/cache/auth source, or update/invalidate the shared auth-store/query cache after wallet mutations.

**Validation**
Add an integration/component test: mock a successful redemption/top-up, assert both wallet stats and dashboard summary cards reflect the refreshed quota without full page reload.

---

### P1 — Checkout redirects use popup-prone `window.open` after awaited API calls

**Evidence**
- Subscription Stripe and Creem handlers call `window.open(...)` after `await paySubscription...`: `web/default/src/features/subscriptions/components/dialogs/subscription-purchase-dialog.tsx:115-145`.
- The same file explicitly documents that user-gesture context is lost across `await` and uses same-tab redirect for Waffo Pancake: `web/default/src/features/subscriptions/components/dialogs/subscription-purchase-dialog.tsx:159-167`.
- Wallet Stripe payment also calls `window.open(...)` after the awaited API request: `web/default/src/features/wallet/hooks/use-payment.ts:97-115`.

**Risk**
Browsers can block payment popups because the open happens after async work, causing apparent payment failures even when the API returned a valid checkout URL.

**Fix direction**
Standardize on same-tab navigation for checkout URLs or synchronously open a blank window during the user gesture and assign its location after the awaited API response.

**Validation**
Add tests around the payment handlers and a browser smoke test that clicks each payment method and verifies navigation/window behavior is not blocked.

---

### P2 — Failed-consumption diagnostics are admin-centric for self-service users

**Evidence**
- Self log formatting strips `admin_info`, `audit_info`, and `stream_status`: `model/log.go:70-85`.
- Reject reason is rendered only for admins: `web/default/src/features/usage-logs/components/dialogs/details-dialog.tsx:705-714`.
- Stream status details are rendered only for admins: `web/default/src/features/usage-logs/components/dialogs/details-dialog.tsx:1000-1040`.
- The table’s stream-error badge depends on `other.stream_status`: `web/default/src/features/usage-logs/components/columns/common-logs-columns.tsx:619-643`.

**Risk**
Users seeing their own failed/partial stream usage may not get enough non-sensitive diagnostic detail to reconcile an error with consumed/refunded quota. Admins retain more detail, but self-service support burden increases.

**Fix direction**
Define a user-safe failure payload (e.g. status/end_reason/error class without channel/internal route details) and preserve it for `/api/log/self`; keep sensitive admin-only fields redacted.

**Validation**
Contract test comparing `/api/log` and `/api/log/self` for a failed stream log; UI test that self-owned failed stream shows safe failure reason.

---

### P2 — i18n/static-key coverage is manual and not CI-gated

**Evidence**
- Dynamic translation keys are handled via a hand-maintained list: `web/default/src/i18n/static-keys.ts:19-260`.
- Usage-log columns translate dynamic labels at runtime (examples: `web/default/src/features/usage-logs/components/columns/common-logs-columns.tsx:188-193`, `web/default/src/features/usage-logs/components/columns/common-logs-columns.tsx:287-289`; audit templates in `web/default/src/features/usage-logs/lib/format.ts:310-405`).
- `bun run i18n:sync` completed successfully during validation and the tracked sync report currently shows zero missing/extras/untranslated for all locales: `web/default/src/i18n/locales/_reports/_sync-report.json:1-40`.
- No PR/release workflow in `.github/workflows` runs `bun run i18n:sync` or asserts the report is clean.

**Risk**
Current locale files are clean, but new dynamic keys can silently fall back to English unless developers remember to update `static-keys.ts` and run sync manually.

**Fix direction**
Add CI that runs `bun run i18n:sync` and fails on a dirty tree or nonzero missing/untranslated counts. Prefer deriving static keys from registries/constants where possible.

**Validation**
Introduce a temporary dynamic key in a test branch and verify CI fails until locales/static keys are updated.

---

### P2 — Frontend tests do not cover audited commercial flows

**Evidence**
- `web/default/package.json:6-18` has no `test` script in the normal script list.
- The inspected tree contains only one test file: `web/default/src/components/ui/dropdown-menu.test.tsx`.
- No usage-log, wallet, dashboard, billing-history, or subscription checkout tests were found by `find web/default/src -type f \( -name '*.test.*' -o -name '*.spec.*' \)`.

**Risk**
The most commercially sensitive frontend flows can regress without test failure, even if a future CI workflow runs available tests.

**Fix direction**
Add targeted tests for usage-log filters/stats, billing-history amount rendering, wallet/dashboard state refresh, and subscription payment branches. Add a `test` script that runs them.

**Validation**
`cd web/default && bun test` should execute the new flow tests and fail on the current defects above until fixed.

---

### P2 — Nightly Docker images have weaker supply-chain metadata than release/alpha images

**Evidence**
- Tagged Docker build enables provenance/SBOM and signs the digest: `.github/workflows/docker-build.yml:76-96`.
- Alpha image build also enables provenance/SBOM and signs Docker Hub/GHCR digests: `.github/workflows/docker-image-alpha.yml:73-97`.
- Nightly build disables provenance and SBOM and has no cosign signing step: `.github/workflows/docker-image-nightly.yml:62-75`.

**Risk**
If nightly images are used for commercial preview/ops, operators cannot rely on the same artifact attestation level as alpha/tagged release images.

**Fix direction**
Enable provenance/SBOM/signing for nightly too, or clearly mark nightly as non-production/internal-only and prevent commercial deployment automation from consuming it.

**Validation**
Post-publish CI verifies cosign signature, provenance, and SBOM for nightly digests.

## Validation commands / outputs

- `cd web && bun install --frozen-lockfile` — PASS, 2841 packages installed.
- `cd web/default && bun run typecheck` — PASS (`$ tsc -b`).
- `cd web/default && bun run build:check` — PASS (`$ tsc -b && rsbuild build`, Rsbuild v2.0.9 built in 3.23s).
- `cd web/default && bun test src/components/ui/dropdown-menu.test.tsx` — PASS, 2 pass / 0 fail.
- `cd web/default && bun run format:check` — PASS, all matched files use Prettier style.
- `cd web/default && bun run i18n:sync` — PASS, report generated; validation artifacts were reverted after inspection to keep source read-only.
- `cd web/default && bun run lint` — FAIL, 105 problems (101 errors, 4 warnings).
- `cd web/default && bun run copyright:check` — FAIL, 7 files need header updates.

## Gaps / unknowns

- No browser E2E was run for dashboard/filter/payment flows in this read-only lane.
- No live backend/database fixture was started; API contract findings are source-level and should be confirmed with integration tests.
- Backend security/vulnerability scans were not run from this lane; workflow inspection found no merge-gated frontend/static/security CI beyond PR metadata checks.
- Two parallel probes returned: code-review probe `019f0c04-4e6a-7882-82de-ee0507ad2295` and architect probe `019f0c05-6c69-77b3-ba1a-aafefc80e634`; independently supported findings from both were integrated.
