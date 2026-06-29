# Execution-Ready Spec: Local Reject Before Upstream Analysis

## Metadata

- Source: `$deep-interview`
- Profile: standard
- Final ambiguity: 0.17
- Threshold: 0.20
- Context type: brownfield
- Context snapshot: `.omx/context/local-reject-before-upstream-20260628T091200Z.md`
- Transcript: `.omx/interviews/local-reject-before-upstream-20260628T091200Z.md`

## Intent

Identify which user requests can be rejected locally before upstream dispatch, to reduce upstream cost exposure, avoid avoidable billing ambiguity, improve abuse resistance, and make risk controls explicit.

## Desired Outcome

Produce an analysis that includes:
- Current local rejection scenarios already implemented.
- Recommended additional rejection scenarios that can be decided before upstream.
- Classification by phase, reason, response posture, observability, and priority.
- Clear boundary between direct reject, rate limit/degrade, and allow.

## In Scope

- Relay/API requests that would otherwise call an upstream model provider.
- Local checks before `Distribute()` and before actual upstream request execution.
- Authentication, authorization, token, group, model, quota, subscription, request shape, body size, rate, concurrency, active connection, attack mode, sensitive text, and channel availability checks.
- New recommendations using a safety/risk-control posture.
- Admin observability and whitelist/recovery recommendations.

## Out of Scope / Non-goals

- No code implementation in this interview output.
- No upstream request to validate rejectability.
- No silent drop recommendations without metrics/logs.
- No replacement for CDN/WAF/high-defense controls.
- No irreversible fixed threshold decisions; thresholds should be configurable.

## Decision Boundaries

The analysis may recommend:
- categories of local rejection;
- suggested default behavior;
- priority and phase;
- likely files/modules to modify later;
- telemetry fields to record.

The analysis must not assume:
- final production thresholds;
- permanent ban policies;
- hidden user appeal workflow details;
- non-configurable false-positive posture.

## Constraints

- Cost safety takes priority for high-risk hits.
- High-risk local rejection must be observable and recoverable.
- Rejections should preserve OpenAI/Claude-compatible error shape where applicable.
- Rules should be configurable where false positives are possible.
- Direct reject should be used only when the decision can be made from local state, request metadata/body, cached config, or already loaded DB/cache data.

## Acceptance Criteria

1. The analysis lists current implemented local reject scenarios with code references.
2. The analysis separates current behavior from proposed additions.
3. Proposed additions identify whether they should be direct reject, rate limit, temporary block, or configurable policy.
4. Each proposed high-risk reject includes required logging/metrics context: rule id, user id, token id, IP, route, model, group, request id, and reason.
5. The output explicitly covers false-positive recovery: whitelist, admin unblock, or appeal-friendly trace.
6. The output names likely touchpoints for later implementation but does not modify code.

## Current Local Reject Scenarios To Include

Pre-auth / cheap guards:
- system overload via `SystemPerformanceCheck`;
- attack mode method/models gate via `AttackModeGuard`;
- route-class request body cap via `RelayRequestBodyLimit`;
- route-class response cap in attack mode via `RelayResponseBodyLimit`;
- pre-auth IP and route-class rate limits via `GlobalRelayRateLimit` and `RelayRouteClassRateLimit`;
- unsupported relay endpoints via `RelayNotImplemented`.

Auth and identity:
- missing/invalid token;
- disabled/banned user;
- token IP restriction miss;
- token group not in user's usable groups;
- deprecated/nonexistent group;
- token context setup failure.

Quota and billing:
- user quota <= 0;
- insufficient pre-consume quota;
- token quota insufficient;
- subscription missing or insufficient;
- pricing/billing expression failure.

Request validation:
- invalid body or too large body;
- missing model/input/messages/query/documents;
- invalid image size/quality/n count;
- invalid audio/rerank/embedding request;
- unsupported relay format;
- sensitive text hit when enabled;
- token estimation failure.

Distribution and availability:
- token model whitelist miss;
- specific channel id invalid or disabled;
- group access denied;
- no available channel for group/model;
- channel setup/context failure;
- downstream kill switch disabled.

Concurrency/rate/resource:
- user concurrent request limit exceeded;
- global relay concurrent limit exceeded;
- model request rate limit exceeded;
- realtime/stream active connection limit exceeded.

## Recommended New Local Reject Scenario Categories

Safety/risk-control additions should be evaluated and prioritized:

1. High-cost parameter envelopes
   - Reject extreme `max_tokens`/`max_output_tokens`, image count/size, audio duration/size, document count, or rerank corpus size before upstream.
   - Use configurable per-group/per-user tier thresholds.

2. Model capability mismatch
   - Reject impossible request/model combinations locally, such as image-only parameters on text-only models, unsupported tool modes, unsupported streaming, or unsupported response format for selected model/channel.

3. Abnormal source and token behavior
   - Reject or temporarily block tokens with rapid IP/country churn, impossible travel, repeated invalid model probes, or high failed-request ratio.
   - Every rejection must record rule id and context for recovery.

4. Repeated local validation failures
   - Temporarily reject clients that repeatedly send malformed JSON, missing models, invalid endpoints, or oversized bodies.
   - This protects parser/DB/cache cost before upstream cost.

5. Quota-risk early guard
   - Reject requests whose estimated minimum cost exceeds remaining user/token/subscription quota by a configured risk margin, instead of relying only on later pre-consume.

6. Channel health/cooldown guard
   - Reject or fail fast when all candidate channels for a model/group are in local cooldown, disabled, exhausted, or recently failure-saturated.
   - Avoid retry storms that cannot succeed locally.

7. Abuse-pattern prompt guard
   - Extend sensitive text checks into configurable abuse categories: credential stuffing prompts, mass scraping instructions, spam automation, or known exploit payload patterns.
   - Keep separate from normal content moderation to avoid overblocking broad model usage.

8. Realtime/streaming cost guard
   - Reject long-lived protocol requests from users/tokens already over active stream/realtime budgets, repeated disconnect/reconnect loops, or missing required protocol headers.

9. Account sharing / resale indicators
   - Reject high-confidence shared-token patterns: simultaneous requests from many IPs/ASNs, route diversity beyond normal API use, or token usage from disallowed geographies.
   - Make whitelist and admin override mandatory.

10. Deployment emergency posture
   - Expand attack mode with local-only reject switches for expensive route classes, unknown models, non-whitelisted groups, and anonymous/high-failure token patterns.

## Observability Requirements

Every high-risk direct reject should record:
- `request_id`
- `rule_id`
- `user_id`
- `token_id`
- `ip`
- `route_class`
- `path`
- `model`
- `group`
- `reason`
- `config_threshold`
- `observed_value`
- `action`
- whether the user/token is whitelisted

## Handoff Options

- `$ralplan`: recommended next step if this should become an implementation plan.
- `$ultragoal`: use after plan approval to execute as durable goals.
- `$team`: useful if splitting backend policy, logging/metrics, frontend admin controls, and tests into parallel lanes.
- Refine further: ask more if threshold policy, whitelist behavior, or frontend admin UX needs tighter product decisions.

