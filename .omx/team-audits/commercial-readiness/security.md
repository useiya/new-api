# Security Lane Commercial Readiness Audit

**Lane:** worker-1 / SECURITY  
**Release tree:** `9b9b19e9d2b42d1ddeaf72ba8b41c692c8d1caab` per `release-tree-manifest.md`  
**Scope:** auth/session/access-control, public/admin/root routes, OAuth/webhook/proxy/metrics exposure, CORS/cookies/headers/TLS assumptions, token/key handling, abuse/rate limiting.  
**Verdict:** **CONDITIONAL — not security-ready for commercial launch until P1 items are fixed or explicitly mitigated.**

## Severity Summary

- **P0:** 0
- **P1:** 3
- **P2:** 2

## P0 Findings

None found in this lane from the inspected repository surfaces.

## P1 Findings

### P1-SEC-1 — Session cookie is always sent without the `Secure` flag

**Evidence**

- `main.go:179-186` creates the cookie session store and hard-codes `Secure: false` while setting a 30-day cookie:
  - `main.go:179` `cookie.NewStore([]byte(common.SessionSecret))`
  - `main.go:182` `MaxAge: 2592000`
  - `main.go:183` `HttpOnly: true`
  - `main.go:184` `Secure: false`
  - `main.go:185` `SameSite: http.SameSiteStrictMode`

**Impact**

Commercial deployments normally terminate TLS at a reverse proxy. With `Secure: false`, a browser may send the session cookie over plain HTTP if any HTTP route, downgrade, misconfigured proxy, health endpoint, or internal hop is reachable. Because this session carries dashboard/admin/root identity for up to 30 days, capture enables account takeover until session expiry or secret rotation.

**Fix direction**

- Make session-cookie security environment-aware but production-safe: default `Secure=true` unless explicitly running local dev.
- Add trusted proxy / external scheme handling if needed, but do not let production cookies be non-Secure.
- Consider adding HSTS at the proxy or app edge and documenting required TLS termination settings.
- Add a regression test that the session cookie includes `Secure; HttpOnly; SameSite=Strict` in production mode.

**Validation to prove fixed**

- Unit/integration: login response `Set-Cookie` contains `Secure`, `HttpOnly`, and `SameSite=Strict` when `GIN_MODE=release` or production env is set.
- Smoke: `curl -I https://<host>/api/status` and a login flow confirm no session cookie is emitted without `Secure`.

---

### P1-SEC-2 — Payment/webhook handlers log raw signatures and full request bodies

**Evidence**

- `controller/topup_stripe.go:162-164` logs `Stripe-Signature` and full `payload` before verification.
- `controller/topup_creem.go:246-255` logs Creem `signature` and full `bodyBytes`, including on missing/failed signature.
- `controller/topup_waffo.go:341-347` logs Waffo `signature` and full `bodyStr`, including failed verification.
- `controller/topup_waffo.go:352-354` logs full body on parse failure.
- `controller/topup_waffo_pancake.go:461-466` logs Pancake `signature` and full `bodyBytes`, including failed verification.
- Static probe: `rg -n "body=%q|signature=%q" controller/topup*.go controller/subscription_payment*.go` returned the above matches.

**Impact**

Webhook payloads and signatures can contain customer identifiers, email/order metadata, provider event IDs, payment state, and replay-relevant signature material. Logging unverified bodies also lets an attacker write arbitrary large/sensitive strings into operational logs. Commercial deployments often ship logs to third-party systems and expose log downloads to privileged users; this creates avoidable PII/secret exposure and incident-response noise.

**Fix direction**

- Never log full webhook bodies or raw signature headers at info/warn level.
- Log only bounded, redacted metadata after verification: provider, event type, trade/order ID, status, request ID, and body length/hash.
- On verification failure, log provider, client IP, body length/hash, and error class only.
- Apply the same redaction to payment creation/debug logs such as Creem request/API-response logging.
- Add a static test/grep gate that rejects `body=%q`, `signature=%q`, and raw `string(bodyBytes)` in webhook log calls.

**Validation to prove fixed**

- Unit/static: `rg -n "body=%q|signature=%q|string\(bodyBytes\)|bodyStr" controller/topup*.go controller/subscription_payment*.go` has no raw webhook logging hits, except tests or explicit redaction helpers.
- Runtime: send valid and invalid webhook samples; logs contain event/trade IDs and body hashes only, not payloads or signatures.

---

### P1-SEC-3 — Revoked/expired/exhausted API tokens can still read usage and recent logs

**Evidence**

- `middleware/auth.go:220-223` documents `TokenAuthReadOnly` as only checking that the token key exists, not token status, expiry, or quota.
- `middleware/auth.go:242-282` fetches the token by key and only rejects missing token or disabled user; it does not reject `TokenStatusDisabled`, expired, or exhausted tokens.
- `router/api-router.go:281-288` exposes `/api/usage/token` through `TokenAuthReadOnly`.
- `router/api-router.go:317-320` exposes `/api/log/token` through `TokenAuthReadOnly`.

**Impact**

If an API token leaks and the owner disables/revokes it, the bearer still works for read-only usage/log endpoints as long as the user account remains enabled. Recent logs can disclose model names, quota data, request IDs, error content, IP-related metadata when enabled, and operational timing. Revocation should terminate all token-authenticated access unless there is a separate, scoped audit credential.

**Fix direction**

- Split semantics: allow exhausted tokens to read quota only if required, but reject disabled/revoked/deleted and expired tokens.
- Prefer reusing `ValidateUserToken` for log access, or add a specific `ValidateUserTokenForReadOnly` that still enforces status and expiry while optionally ignoring quota exhaustion.
- Add tests for disabled, expired, exhausted, and deleted token states against `/api/usage/token` and `/api/log/token`.
- If product intentionally keeps historical read access for exhausted tokens, document it and return only minimal quota summary, not logs.

**Validation to prove fixed**

- Tests: disabled and expired tokens receive 401/403 for both `/api/usage/token` and `/api/log/token`.
- Tests: exhausted-token behavior is explicitly asserted according to product decision.
- Manual: create token, call endpoint, disable token, repeat call; second call must fail for log access.

## P2 Findings

### P2-SEC-1 — Full API-token reveal endpoints lack step-up verification/audit parity with channel-key reveal

**Evidence**

- `router/api-router.go:267-279` protects token routes with `UserAuth`; `POST /api/token/:id/key` and `POST /api/token/batch/keys` add only `CriticalRateLimit` and `DisableCache`.
- `controller/token.go:80-95` returns the full token key via `token.GetFullKey()`.
- `controller/token.go:338-358` returns up to 100 full token keys in one batch.
- By contrast, `router/api-router.go:236` protects channel-key reveal with `RootAuth`, `CriticalRateLimit`, `DisableCache`, and `SecureVerificationRequired`.
- `controller/channel.go:404-438` documents/records high-risk channel key reveal, while token reveal has no comparable audit event.

**Impact**

API tokens are bearer credentials that can spend user quota and access upstream relay APIs. A long-lived dashboard session, browser compromise, or XSS can reveal all user token secrets without recent password/2FA/passkey confirmation. This is less severe than cross-user exposure because ownership checks exist, but it is weak for a commercial control plane.

**Fix direction**

- Require recent secure verification for token key reveal and batch reveal, similar to channel-key reveal.
- Add audit logs for token secret view events without storing the secret.
- Consider replacing repeated reveal with one-time display on creation plus rotate/regenerate flow.

**Validation to prove fixed**

- Tests: token key reveal without recent verification returns `VERIFICATION_REQUIRED`.
- Tests: after valid secure verification, only owned token IDs can be revealed.
- Audit check: token key reveal writes a non-secret audit log entry.

---

### P2-SEC-2 — Global CORS helper is overly permissive for production surfaces

**Evidence**

- `middleware/cors.go:9-15` sets `AllowAllOrigins=true`, `AllowCredentials=true`, and `AllowHeaders=[]string{"*"}`.
- `router/relay-router.go:14` applies this CORS helper globally to relay routes.
- `router/dashboard.go:15-21` applies the helper to dashboard billing compatibility routes.
- `router/api-router.go:281-320` applies the helper to token usage/log read endpoints.
- Library behavior confirmed in `github.com/gin-contrib/cors@v1.7.2`: `utils.go:14-22` emits both `Access-Control-Allow-Credentials: true` and wildcard `Access-Control-Allow-Origin: *` when configured this way.

**Impact**

Browsers will not expose credentialed cookie responses with wildcard origin, so this is not an immediate cookie exfiltration finding. However, production APIs advertising wildcard origin plus credentials and wildcard request headers expands browser-based abuse surface for bearer-token workflows and makes deployment policy harder to reason about. It also conflicts with tighter origin controls expected for a commercial dashboard/control plane.

**Fix direction**

- Separate public relay CORS from dashboard/control-plane CORS.
- For dashboard/session endpoints, use an explicit allowlist derived from `FRONTEND_BASE_URL`, `SERVER_ADDRESS`, and configured trusted domains.
- Remove `AllowCredentials=true` from pure bearer-token relay paths unless a concrete browser credential use case requires it.
- Replace wildcard headers with a bounded list (`Authorization`, content type, provider compatibility headers) where feasible.

**Validation to prove fixed**

- Tests: untrusted `Origin` receives 403/no CORS headers on dashboard/session endpoints.
- Tests: trusted frontend origin receives exact `Access-Control-Allow-Origin` and `Vary: Origin`.
- Tests: relay bearer-token routes still support documented OpenAI/Anthropic/Gemini browser use cases.

## Validation Evidence

- **PASS:** `go test ./controller -run 'Test(GetTokenKey|Token|UserSession|PaymentWebhookAvailability|Model)'`
  - Output: `ok github.com/QuantumNous/new-api/controller 1.759s`.
- **PARTIAL/FAIL:** `go test ./middleware ./controller ./common ./model`
  - `middleware`, `common`, and `model` passed.
  - `controller` failed at `TestListModelsTokenLimitIncludesTieredBillingModel` and emitted `sql: database is closed`; this appears outside the security lane but blocks a clean package-level signal.
- **FAIL:** `go test ./...`
  - Fails at repository setup because `main.go` embeds `web/classic/dist` and that directory is absent in this worktree.
  - Also fails existing controller model-list test and Claude conversion tests (`TestRequestOpenAI2ClaudeMessage_*`).
- **GAP:** `gopls check main.go middleware/auth.go middleware/cors.go controller/token.go controller/channel.go controller/topup_*.go router/api-router.go`
  - Could not run because `gopls` is not installed in this worker environment.
- **STATIC PROBE:** `rg -n "Secure:\s*false|AllowAllOrigins\s*=\s*true|GetFullKey\(|TokenAuthReadOnly\(|body=%q|signature=%q" ...`
  - Confirmed the security patterns cited above.

## Gaps / Unknowns

- This worker audited the clean team worktree plus the release manifest. The manifest says the original workspace had many uncommitted changes; findings that depend on those dirty changes should be rechecked in the original workspace before launch.
- I did not run frontend/browser e2e checks; frontend/CI is assigned to another lane.
- I did not test live TLS/proxy headers because no deployed environment was provided.
- OAuth/OIDC was inspected at code level for state validation and user binding; no live provider callback test was run.

## Delegation Evidence

- Subagents spawned: 1 (`verifier` security probe, thread `019f0bf8-0d49-7a62-bac8-2b14259471be`).
- Subagent model requested by task contract: `gpt-5.4-mini` via role-constrained verifier agent.
- Serial repo/search commands before spawn: 1 broad inbox/task/context read; the probe was spawned before deeper repo inspection.
- Findings integrated: none from child output because the subagent did not return within the 180s wait window; direct audit evidence above was used to avoid blocking the team lane.

## Launch-Readiness Judgement for Security/Exposure

Security lane is **not PASS**. It is **CONDITIONAL**: no P0 was found, but the P1 items should be fixed or explicitly mitigated before commercial launch. The highest-priority fixes are enabling production `Secure` session cookies, redacting webhook/payment logs, and making token revocation terminate read-only token log/usage access.
