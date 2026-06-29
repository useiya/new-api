# Deep Interview: Local Reject Before Upstream

Metadata:
- Profile: standard
- Context type: brownfield
- Final ambiguity: 0.17
- Threshold: 0.20
- Context snapshot: `.omx/context/local-reject-before-upstream-20260628T091200Z.md`

## Transcript Summary

Initial request: analyze which system scenarios can directly reject user requests without sending work to upstream providers.

Round 1:
- Question: should scope be only current audit, current audit plus recommendations, or implementation plan?
- Answer: current audit plus recommendations.

Round 2:
- Question: should new reject recommendations be conservative, cost-protection oriented, or safety/risk-control oriented?
- Answer: safety/risk-control oriented.

Round 3:
- Question: what should happen for suspicious but uncertain requests?
- Answer: cost safety first; high-risk hits can be rejected first, then recovered by whitelist or appeal.

Round 4:
- Pressure pass: if a paying user is legitimate but has high cost, high frequency, or changing IPs, what should happen?
- Answer: reject first but automatically record rule hit, user, token, IP, and context so admins can quickly unblock or whitelist.

## Clarity Breakdown

| Dimension | Score | Notes |
| --- | ---: | --- |
| Intent | 0.90 | Reduce upstream cost and risk by rejecting locally when possible. |
| Outcome | 0.90 | Produce an audit of existing local rejects plus recommended additions. |
| Scope | 0.85 | Analysis and recommendations only; no implementation in this mode. |
| Constraints | 0.80 | Safety/risk-control posture, configurable and observable. |
| Success Criteria | 0.80 | Clear scenario matrix with current/new, phase, reason, and handling. |
| Context | 0.85 | Relay chain and local checks were inspected in code and docs. |

## Decisions

- Include both existing local rejection scenarios and suggested new scenarios.
- Use safety/risk-control posture, not only low false-positive posture.
- Prefer cost safety when rules indicate high risk.
- For legitimate users caught by high-risk rules, reject first but always auto-log enough context for admin recovery or whitelist.

## Non-goals

- Do not implement code in the deep-interview phase.
- Do not rely on upstream provider calls to determine rejection.
- Do not propose silent drops without observability.
- Do not replace edge/CDN/WAF controls; application-layer rejection is one layer.

## Decision Boundaries

The follow-up analysis may decide categorization, priority, suggested file touchpoints, and recommended default behavior. It should not decide irreversible production thresholds without operator configuration.

## Brownfield Evidence

Current local rejection or guard points found:
- `router/relay-router.go`: relay middleware order before upstream dispatch.
- `middleware/relay_rate_limit.go`: pre-auth IP and route-class rate limiting.
- `middleware/relay_security.go`: attack mode, body limits, downstream kill switch, active connection limits.
- `middleware/auth.go`: token parsing, validation, user status, token IP restrictions, group checks, token context setup.
- `middleware/concurrent_limit.go`: user and global relay concurrency limits.
- `middleware/model-rate-limit.go`: per-user/group model request rate limits.
- `middleware/distributor.go`: request model extraction, token model whitelist, group access, disabled/specific channel, no available channel.
- `middleware/performance.go`: system CPU/memory/disk overload rejection.
- `controller/relay.go`: request validation, sensitive words, token estimation, pricing, and billing/pre-consume checks.
- `relay/helper/valid_request.go`: model/input/messages/query/documents/image/audio parameter validation.
- `service/billing_session.go` and `service/pre_consume_quota.go`: user quota, token quota, subscription quota, billing preference fallback checks.

## Pressure-Pass Finding

The main risk is false-positive rejection for legitimate high-value users. The accepted policy is to keep cost safety first but make every high-risk rejection traceable and recoverable through logs, admin actions, whitelist, or appeal.

