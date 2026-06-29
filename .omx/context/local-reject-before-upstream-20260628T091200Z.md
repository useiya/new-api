# Local Reject Before Upstream Context Snapshot

Task statement: analyze which system scenarios can reject a user request locally without sending work to an upstream provider.

Desired outcome: classify existing local rejection points and clarify product boundaries for any additional local reject rules.

Stated solution: not yet specified; user asked for analysis via `$deep-interview`.

Probable intent hypothesis: reduce upstream cost, avoid ambiguous billing, improve abuse resistance, and fail fast for requests that are invalid, unauthorized, unsafe, or impossible to serve.

Known facts/evidence:
- Relay routes run several guards before upstream dispatch. Main `/v1` order includes `SystemPerformanceCheck`, `AttackModeGuard`, `RelayRequestBodyLimit`, `RelayResponseBodyLimit`, `GlobalRelayRateLimit`, `RelayRouteClassRateLimit`, `TokenAuth`, `UserConcurrentLimit`, `RelayGlobalConcurrentLimit`, `ModelRequestRateLimit`, `RelayActiveConnectionLimit`, then `Distribute` and controller handlers.
- `RelayDownstreamGuard` is mounted on requests that dispatch upstream work and can reject when downstream calls are disabled.
- `TokenAuth` rejects missing/invalid token, disabled user, token IP restrictions, group access, deprecated group, and token context setup errors before distribution/upstream.
- `Distribute` rejects invalid body/model extraction, disabled/specific channel, token model whitelist misses, group access denial, missing model, and no available channel before upstream dispatch.
- `controller.Relay` rejects invalid request schema, sensitive words, token estimation failure, pricing failure, and billing/pre-consume failure before the retry/upstream loop.
- `RelayNotImplemented` rejects unsupported compatibility endpoints locally.
- Docs note DDoS/local guardrails, but some older sections are stale relative to current code because relay pre-auth rate limits now exist.

Constraints:
- This interview is requirements-only; no implementation should be performed in this mode.
- Need distinguish facts found in code from policy decisions about what should be newly rejected.
- Must avoid asking user for discoverable code facts.

Unknowns/open questions:
- Whether scope is only current implementation audit or also a new improvement plan.
- Whether "直接拒绝" should include security/abuse only, business eligibility, request validation, cost-control heuristics, and/or safety/content policy.
- Whether false-positive tolerance should be strict fail-closed or conservative fail-open for ambiguous cases.

Decision-boundary unknowns:
- Which categories may be enforced without user confirmation.
- Whether local rejection may add new API error codes/response messages or must preserve existing OpenAI/Claude-compatible response shapes.
- Whether to log all local rejects as usage/other logs or security metrics only.

Likely codebase touchpoints:
- `router/relay-router.go`
- `middleware/relay_rate_limit.go`
- `middleware/relay_security.go`
- `middleware/auth.go`
- `middleware/concurrent_limit.go`
- `middleware/model-rate-limit.go`
- `middleware/distributor.go`
- `middleware/performance.go`
- `controller/relay.go`
- `relay/helper/valid_request.go`
- `service/billing_session.go`
- `service/pre_consume_quota.go`
- `docs/DDoS安全方案-落地改造清单.md`
- `docs/并发与速率限制功能详解.md`

Relevant repo docs/rules/context inspected:
- `AGENTS.md` project conventions were provided by the user.
- `docs/DDoS安全方案-落地改造清单.md`
- `docs/并发与速率限制功能详解.md`
- Existing `.omx/context` snapshots were listed; none directly matched this task.

Terminology or doc/code conflicts found:
- DDoS doc still contains an older "missing relay pre-auth rate limit" discussion, while current route code has `GlobalRelayRateLimit` and `RelayRouteClassRateLimit` before `TokenAuth`.

Prompt-safe initial-context summary status: not_needed
