# Deep Interview Spec: Commercial Readiness Hidden Bug Audit

## Metadata
- Date: 2026-06-27 UTC
- Skill: deep-interview
- Profile: standard
- Rounds: 5
- Final ambiguity: 11.8%
- Threshold: 20%
- Context type: brownfield
- Context snapshot: `.omx/context/commercial-readiness-hidden-bugs-20260627T155135Z.md`
- Transcript summary: `.omx/interviews/commercial-readiness-hidden-bugs-20260627T161212Z.md`

## Intent
The user is preparing the system for commercial use and wants confidence that the codebase is safe enough for a public paid SaaS launch from a **system engineering** perspective. The next phase should identify hidden bugs and launch blockers, then prepare a remediation plan that can be handed to an execution workflow.

## Desired outcome
Produce a ranked system audit checklist and downstream auto-fix plan/spec covering hidden bugs, launch blockers, and optimization needs. The output should support later automated remediation, but this deep-interview phase must not implement changes directly.

## In scope
Audit the system/codebase for a public paid SaaS deployment, including:

1. Security defects inside the system
   - Auth/session/access control mistakes
   - Public/admin/root route exposure
   - SSRF/file/proxy risks
   - Panic/error/log leakage
   - CORS/cookie/TLS/security header defaults
   - Secret/token/key handling
   - Abuse/rate-limit bypasses

2. Internal financial correctness
   - Balance/quota accounting
   - Consumption logs and failure logs
   - Pre-consume/settlement/refund compensation
   - Concurrent requests and double-charge/double-refund risk
   - Missing usage fallback behavior
   - User/group/subscription/statistics consistency

3. Reliability and operational readiness
   - Channel retry/fallback behavior
   - Streaming/SSE/gzip/proxy edge cases
   - Task polling and async task timeout/refund behavior
   - DB transactionality and cross-DB compatibility
   - Redis fallback/degraded mode behavior
   - Observability, audit logs, metrics, health checks

4. Hidden bug hunt
   - Panics/nil dereference/data races
   - Cross-provider request/response conversion edge cases
   - DTO zero-value preservation for upstream relay requests
   - JSON wrapper rule violations in touched business logic
   - Frontend/API contract mismatches affecting system behavior

5. Release and deployment system quality
   - CI gates, govulncheck, tests, build reproducibility
   - Docker/runtime defaults
   - Migration safety across SQLite/MySQL/PostgreSQL

## Out of scope / non-goals
The user explicitly excluded:

- External policy/legal/regulatory risk
- ICP/filing/licensing/AI-service compliance judgments
- Tax/invoice/customer-service/operations policy
- Third-party payment-provider business risk, acquiring/settlement/refund policy, payment compliance, or external payment-channel due diligence

Important boundary: **external payment risk is excluded, but internal billing/quota/balance/consumption correctness remains in scope.**

## Decision boundaries
Downstream workflow may decide without asking:

- Which system modules to inspect first based on risk evidence
- How to rank issues as P0/P1/P2 using system launch-blocker criteria
- Which non-destructive local tests, static checks, grep scans, and builds to run
- Which remediation plan shape to produce for later execution

Downstream workflow should ask or stop before:

- Using real production credentials or touching external production services
- Making destructive data/schema changes without migration/backout plan
- Treating legal/compliance/business-payment matters as technical blockers beyond the stated non-goals
- Removing or renaming protected project/organization identifiers

## Constraints
- Follow repository rules: common JSON wrappers, cross-DB compatibility, protected branding, Bun for frontend, verification before claims.
- If auditing billing expression code, first read `pkg/billingexpr/expr.md`.
- Maintain evidence-vs-inference separation.
- Do not assume docs are authoritative when code differs; call out mismatches.
- Keep outputs actionable: each issue should include evidence, risk, fix direction, and validation path.

## Testable acceptance criteria
A successful downstream audit should deliver:

1. A ranked issue list with P0/P1/P2 severity.
2. For each issue:
   - concrete file/function/route evidence,
   - risk explanation for public paid SaaS system use,
   - whether it is a launch blocker,
   - minimal remediation approach,
   - verification command/test/manual check.
3. Explicit statement of “system-only commercial readiness” with external policy/payment/compliance risks excluded.
4. Dedicated section for internal billing/quota/consumption consistency.
5. Dedicated section for hidden bugs/regression-prone edge cases.
6. A follow-up auto-fix plan suitable for `$ultragoal`, `$ralplan`, `$autopilot`, or `$team`.
7. Fresh validation evidence or explicit validation gaps.

## Assumptions exposed and resolutions
- Initial ambiguity: “商用” could mean internal use, private customer deployment, or public SaaS. Resolved: public paid SaaS.
- Boundary ambiguity: “不管支付” could exclude all financial accounting. Resolved: exclude external payment-channel/business risk only; include internal billing/quota consistency.
- Delivery ambiguity: user wants audit plus downstream auto-fix plan, not direct changes in this deep-interview phase.

## Pressure-pass findings
Round 4 revisited the Round 3 non-goal answer to separate external payment risk from system-internal billing correctness. This materially changed the audit scope: internal quota/balance/consumption remains a first-class risk domain.

## Brownfield evidence vs inference notes
Evidence from preflight:
- README describes lawful AI gateway / organization management / usage analytics / cost accounting / private deployment scenarios and regulatory obligations for public generative AI services.
- `docs/安全加固方案.md` defines commercial hardening objectives around data leakage, API abuse, debug leaks, TLS, observability, and compliance foundation.
- Prior P0/P1 hardening docs exist, but current audit should not assume completion solely from docs.
- Recent session validations included Go tests, govulncheck, frontend builds, and workflow YAML parse.

Inference to verify downstream:
- Because this is public paid SaaS, system-internal billing correctness, abuse prevention, and observability should be treated as launch-critical even though external payment/compliance risks are excluded.

## Docs / terminology ledger
Inspected or referenced:
- Active AGENTS/project rules
- `README.md`, `README.en.md`
- `docs/安全加固方案.md`
- `docs/P0安全修复说明.md`
- `docs/P1修复执行总结.md`
- `docs/需求分析与评估报告.md`
- `.omx/context/*` listing

Terminology decisions:
- “商用” = public paid SaaS system launch readiness for this audit.
- “支付不看” = external payment provider/business/compliance risk excluded; internal accounting remains included.
- “隐藏 bug” = code/system defects, edge cases, race/data consistency problems, and system contract mismatches that may not be covered by ordinary happy-path tests.

## Recommended execution bridge
Default next step: `$ralplan` or `$ultragoal` using this spec.

- Use `$ralplan` first if you want consensus-style audit architecture/test-shape planning before execution.
- Use `$ultragoal` if you want a durable goal ledger to perform the audit and later execute fixes.
- Use `$team` if parallel lanes are needed: security, billing, reliability, frontend/API, CI/deploy.
- Use `$autopilot` if you want the audit-to-fix loop to proceed automatically after this spec.

Suggested first downstream task:
> Perform a system-only public SaaS launch-gate audit and hidden-bug hunt for new-api using `.omx/specs/deep-interview-commercial-readiness-hidden-bugs.md`, then produce a ranked P0/P1/P2 issue list and an auto-fix plan. Do not include legal/compliance/external payment business risks. Do include internal billing/quota/balance/consumption consistency.

## Residual risk
Ambiguity is below threshold, but downstream audit still needs fresh code inspection and validation because the repository is currently dirty with many pre-existing changes and docs may not match implementation.

## Condensed transcript
- Round 1: Q: 你说准备商用了，这次分析最想得到哪一种结果？ / A: 用户选择 1 和 2：上线放行审计 + 隐藏 Bug 挖掘
- Round 2: Q: 首版商用场景是哪一种？ / A: 用户选择 3：公开 SaaS 收费服务
- Round 3: Q: 哪些内容本轮不作为上线阻断项？ / A: 用户说明：只管系统，不管其他政策风险，也不管支付、合规性等其他因素。
- Round 4: Q: 是否排除第三方支付但保留系统内部计费一致性审计？ / A: 是，内部计费一致性仍在范围内。
- Round 5: Q: deep-interview 结束后希望交付哪种结果作为下一步输入？ / A: 用户选择 3：审计清单 + 后续自动修复计划。先输出可执行规格，然后交给后续 workflow 修复。
