# Team Context - System-only Commercial Readiness Hidden-Bug Audit

## Task statement
Run a four-lane read-only audit before commercial launch of this new-api gateway. Scope is only the system/repository. Exclude external policy/legal/compliance and third-party payment business risk. Include internal credit-in/accounting/quota/billing/log/stat correctness.

## Desired outcome
Produce four lane reports plus a leader summary of hidden bugs and launch blockers:
- security/exposure
- billing/accounting/usage logs
- reliability/async/DB/Redis/relay streaming
- frontend usage-log/API contract + CI/build/static checks

## Hard gates from approved ralplan
- Bind audit to exact release tree: see `.omx/team-audits/commercial-readiness/release-tree-manifest.md`.
- P0 must be zero before launch.
- P1 requires fix/mitigation/alert/manual reconciliation before launch.
- Silent/unobservable accounting inconsistency is unacceptable.
- Legacy video task billing bypass must prove equivalent idempotency/refund semantics or be treated as P0/P1.
- Partial commit failures require searchable alert/reconciliation/manual repair path.

## Prior approved artifacts
- `.omx/specs/deep-interview-commercial-readiness-hidden-bugs.md`
- `.omx/plans/prd-commercial-readiness-hidden-bugs.md`
- `.omx/plans/test-spec-commercial-readiness-hidden-bugs.md`
- `.omx/plans/ralplan-dr-commercial-readiness-hidden-bugs.md`
- `.omx/plans/architect-review-commercial-readiness-hidden-bugs.md`
- `.omx/plans/critic-review-commercial-readiness-hidden-bugs.md`
- `.omx/plans/ralplan-handoff-commercial-readiness-hidden-bugs.json`
- `.omx/state/ralplan-commercial-readiness-hidden-bugs.json`

## Worker lane assignment
Use worker identity/index:
- worker-1 => SECURITY lane. Audit auth/session/access-control, public/admin/root routes, OAuth/webhook/proxy/metrics exposure, CORS/cookies/headers/TLS assumptions, token/key handling, abuse/rate limiting. Report to `/Users/libo/Work/projects/code/tools/new-api/.omx/team-audits/commercial-readiness/security.md`.
- worker-2 => BILLING lane. Audit internal credit-in, wallet/subscription/quota, pre-consume/settle/refund/missing usage, logs/stats, partial commit failure, reconciliation. Read `pkg/billingexpr/expr.md` first if touching expression billing. Report to `/Users/libo/Work/projects/code/tools/new-api/.omx/team-audits/commercial-readiness/billing.md`.
- worker-3 => RELIABILITY lane. Audit async tasks/legacy video task, task polling/CAS/refund, channel fallback/retry, streaming/SSE/gzip/body cleanup, DB transactions/cross-DB/Redis degraded, migrations. Report to `/Users/libo/Work/projects/code/tools/new-api/.omx/team-audits/commercial-readiness/reliability.md`.
- worker-4 => FRONTEND-CI lane. Audit usage-log UI/API contract including failed consumption logs, dashboard/wallet/subscription consistency, i18n/static key risk, frontend build/test/lint and backend CI/security scans as available. Report to `/Users/libo/Work/projects/code/tools/new-api/.omx/team-audits/commercial-readiness/frontend-ci.md`.

## Output contract for each lane report
Include:
1. verdict (`BLOCKER`, `CONDITIONAL`, or `PASS for this lane`)
2. P0/P1/P2 findings with concise title
3. evidence: exact file:line and commands/output used
4. fix direction
5. validation commands/tests to prove fixed
6. gaps/unknowns that remain

## Constraints
Read-only audit of business/source code. Do not edit source files. It is acceptable to write lane reports under `/Users/libo/Work/projects/code/tools/new-api/.omx/team-audits/commercial-readiness` and to update team state. Protected project identity strings must not be modified.
