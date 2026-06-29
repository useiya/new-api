# Reliability Lane Audit - Commercial Readiness

**Lane:** worker-3 RELIABILITY — async/relay/DB/Redis audit, completed under worker-1 claim after worker-3 handoff.  
**Audited source tree:** `9b9b19e9d2b42d1ddeaf72ba8b41c692c8d1caab` source plus report-only worker commit history.  
**Scope:** async tasks/legacy video task, task polling/CAS/refund semantics, channel fallback/retry, streaming/SSE/gzip/body cleanup, DB/cross-DB/Redis degraded paths, migrations.  
**Source-edit status:** read-only source audit; report artifact only.

## Verdict

**BLOCKER for this lane.** Two P0 async task accounting paths can charge or retain quota without an equivalent durable pollable task/refund/settlement record. Public paid launch should wait until P0 is fixed and P1 paths have alerting plus manual reconciliation.

## P0 Findings

### P0-1: Async task submit settles/logs before task insert; insert failure charges without a pollable task record

**Evidence**
- `controller/relay.go:572-597` executes success handling as: `SettleBilling(...)`, `LogTaskConsumption(...)`, construct task, then `task.Insert()`. If insert fails, the code only calls `common.SysError("insert task error: ...")` and remains in the success flow.
- `service/billing.go:32-78` shows `SettleBilling` mutates billing state before the task row is inserted.
- `service/task_billing.go:17-65` records task consumption/stats before the task row is inserted.
- `model/task.go:360-363` shows `Task.Insert()` is a plain `DB.Create` with no transaction tying it to settlement/logging.
- `model/task.go:48` has only a non-unique `task_id` index, so there is no DB-level idempotency guard for public task IDs.
- `common/sys_log.go:24-28` shows `SysError` writes to process stderr, not a durable repair/reconciliation ledger.

**Impact**
A successful upstream async submission can be billed and logged while the local `tasks` row is missing. The user then has no pollable task, the poller cannot refund or settle later, and operations only get a process-log line rather than a searchable repair queue. This violates the approved hard gate: partial commit failures require a searchable alert/reconciliation/manual repair path.

**Fix direction**
- Make async submit atomic from the system perspective: create the task row before final settlement, or wrap task insert + billing transition + consumption log in a DB transaction/outbox workflow.
- If upstream task creation succeeds but local persistence fails, commit a durable compensating incident keyed by `request_id`, `public_task_id`, `upstream_task_id`, `user_id`, `quota`, and `billing_source`.
- Treat `task.Insert()` and `SettleBilling()` failures as request failures unless a durable repair record is committed.
- Add uniqueness/idempotency for public task IDs/request IDs so retries cannot double-charge or orphan tasks.

**Validation to prove fixed**
- Add fault-injection tests that force `task.Insert()` failure after fake upstream success and assert no net user/token/subscription quota charge remains **or** a durable reconciliation record exists.
- Add fault-injection tests that force `SettleBilling()` failure and assert no successful task response/log is committed without repair metadata.
- Run: `go test ./controller ./service ./model -run 'Task|Billing|Insert|Settle|Reconcile' -count=1`.

### P0-2: User-triggered realtime fetch can terminally update Gemini/Vertex tasks without refund/settlement logic

**Evidence**
- `relay/relay_task.go:379-385` calls `tryRealtimeFetch(originTask, isOpenAIVideoAPI)` for Gemini/Vertex task fetches before the normal DTO response path.
- `relay/relay_task.go:421-478` fetches upstream status, mutates `task.Status`, `task.Progress`, and `task.PrivateData.ResultURL`, then persists via `task.UpdateWithStatus(snap.Status)`.
- `relay/relay_task.go:421-500` does not call `settleTaskBillingOnComplete(...)` or `RefundTaskQuota(...)`.
- `service/task_polling.go:494-498` is where normal polling invokes settlement/refund after a terminal update.
- `model/task.go:306-314` excludes `SUCCESS`/`FAILURE` tasks from future polling. Once realtime fetch marks a task terminal, the poller will not later run the missing billing adjustment/refund.

**Impact**
For Gemini/Vertex tasks, a normal user status fetch can permanently move a task to `SUCCESS` or `FAILURE` outside the audited polling/CAS/billing flow. Failure may not refund pre-consumed quota; success may not run adaptor/token-based differential settlement. This matches the handoff's legacy video-task billing-bypass hard gate and is a launch blocker unless equivalent idempotency/refund semantics are proven.

**Fix direction**
- Route realtime terminal transitions through the same CAS + billing helper used by polling, or do not persist terminal status from fetch; let the poller own terminal transitions.
- If realtime fetch must persist, use one shared function that snapshots, CAS-updates terminal state, and only on CAS win runs `settleTaskBillingOnComplete` or `RefundTaskQuota`.
- Add tests for realtime fetch success/failure that assert wallet, token, subscription, and logs match polling behavior and that CAS losers do not double-settle/refund.

**Validation to prove fixed**
- Add tests around `videoFetchByIDRespBodyBuilder` / `tryRealtimeFetch` with fake Gemini/Vertex adaptors for terminal success and failure.
- Run: `go test ./relay ./service ./model -run 'RealtimeFetch|TaskBilling|CAS|Refund|Settle' -count=1`.

## P1 Findings

### P1-1: Polling failure bulk-updates can mark tasks failed without refund and without CAS

**Evidence**
- `service/task_polling.go:109-123` marks tasks with empty upstream IDs as `FAILURE`/`100%` via `model.TaskBulkUpdateByID(...)`; no refund path is called.
- `service/task_polling.go:170-188` handles Suno channel-cache lookup failure by bulk-marking affected tasks `FAILURE`/`100%`; no refund path is called.
- `service/task_polling.go:305-322` handles video channel-cache lookup failure by bulk-marking affected tasks `FAILURE`/`100%`; no refund path is called.
- `model/task.go:430-435` explicitly warns `TaskBulkUpdateByID` has no CAS guard and must not be used in billing/quota lifecycle flows.

**Impact**
Operationally realistic failures such as deleted/disabled/missing channel cache or malformed/legacy task rows can terminally fail tasks while retaining pre-consumed quota. Because progress becomes `100%` and status is terminal, normal polling will not repair it. The no-CAS bulk update can also race with a concurrent successful terminal transition.

**Fix direction**
- Replace billing-relevant `TaskBulkUpdateByID` terminal transitions with per-task `UpdateWithStatus` and run `RefundTaskQuota` on CAS win.
- For missing upstream IDs, create an explicit repair/reconciliation status if refund cannot be safely determined.
- Add tests for cache-miss and empty-upstream-ID paths that assert refund/log behavior and CAS loser behavior.

**Validation to prove fixed**
- Add focused tests in `service/task_polling_test.go` for each bulk-failure branch.
- Run: `go test ./service ./model -run 'TaskPolling|Bulk|Refund|CAS' -count=1`.

### P1-2: Async task settlement/refund is not transactionally tied to task quota update/logging

**Evidence**
- `service/task_billing.go:208-245` adjusts funding, then token quota, then mutates `task.Quota`, then records a task billing log; failures after funding adjustment are logged/returned but not atomically rolled back.
- `service/task_billing.go:158-181` refunds funding, then token quota, then writes a refund log; token/log failures after funding refund are only logged.
- `model/user.go:887-927` and `model/token.go:375-421` perform user/token quota updates independently and may schedule Redis cache mutations asynchronously.
- `model/log.go:383-386` shows task billing log write failures are only `SysLog` entries.

**Impact**
The improved polling CAS prevents double terminal transitions, but the accounting side can still partially commit: wallet/subscription adjusted while token quota/log/task quota field is not updated, or refund funding succeeds while token quota/log fails. These inconsistencies are not guaranteed to become user/admin usage logs or repair-table records. Under the handoff gate, P1 paths require alerting and manual reconciliation before launch.

**Fix direction**
- Introduce an accounting transaction/outbox for task terminal settlement/refund that records intended deltas and commit status before applying side effects.
- At minimum, write a durable `LogTypeError`/repair record with request/task/user/token/subscription IDs whenever any post-funding step fails.
- Consider DB transactions for DB-backed user/subscription/token/log mutations when Redis batch mode is disabled; add explicit reconciliation for async Redis/batch modes.

**Validation to prove fixed**
- Fault-injection tests for token quota update failure and log write failure after funding changes.
- Reconciliation test that can find and repair every partial-commit class by task ID/request ID.

## P2 Findings

### P2-1: Redis quota cache mutations can diverge transiently from DB source of truth

**Evidence**
- User quota reads prefer Redis and fall back to DB on Redis errors: `model/user.go:783-808`.
- User quota changes launch cache mutations asynchronously before/around DB writes: `model/user.go:887-927`.
- Token quota reads and writes use similar Redis-first/asynchronous mutation paths: `model/token.go:255-276`, `model/token.go:375-421`.

**Impact**
A Redis mutation failure or DB failure after a cache mutation can temporarily overstate/understate quota and affect admission control. This appears bounded by cache TTL/sync, so it is P2 rather than a launch blocker, but paid quota systems should expose drift detection.

**Fix direction**
- Move quota cache updates after confirmed DB commit and prefer cache invalidation over arithmetic mutation on failure-prone paths.
- Add periodic DB-vs-Redis drift metrics or an admin repair command for user/token quota cache.

**Validation to prove fixed**
- Unit tests with fake Redis failures around `IncreaseUserQuota`, `DecreaseUserQuota`, `IncreaseTokenQuota`, `DecreaseTokenQuota`.
- Add a drift-check command/test that recomputes cache from DB.

### P2-2: SSE EOF without provider `[DONE]` is treated as normal stream end

**Evidence**
- `relay/helper/stream_scanner.go:267-273` sets `StreamEndReasonEOF` when scanner finishes without a scanner error.
- `relay/common/stream_status.go:88-95` treats EOF as a normal end.
- Existing tests assert this behavior in `relay/helper/stream_scanner_test.go` around EOF-without-DONE coverage.

**Impact**
For protocols where `[DONE]` is expected, a truncated upstream stream can be logged as normal unless usage parsing records another error. This is not clearly wrong for every provider, but it weakens observability of partial streaming failures.

**Fix direction**
- Make EOF-before-DONE provider/protocol-aware: normal for providers that do not send `[DONE]`, suspicious/error for OpenAI-compatible SSE where `[DONE]` is required.
- Add stream status fields to usage logs for EOF-without-DONE even when classified as nonfatal.

**Validation to prove fixed**
- Protocol-specific stream scanner tests for OpenAI-compatible EOF-before-DONE versus providers that legitimately EOF.

## Positive Findings / Non-blocking Checks

- Active polling uses `UpdateWithStatus` CAS for ordinary video terminal transitions and tests cover CAS win/lose (`service/task_polling.go:473-499`, `model/task.go:404-417`, `service/task_billing_test.go` CAS coverage).
- The older `controller/task_video.go` path contains direct `encoding/json` usage and older wallet-only refund semantics (`controller/task_video.go:152-275`), but repository search found no references to `UpdateVideoTaskAll`; active startup wires `controller.UpdateTaskBulk()` to `service.TaskPollingLoop()` (`controller/task.go:17-20`, `main.go:134-140`). Treat it as dead-code cleanup risk unless external builds call it.
- Streaming body handling has explicit response-body close and cleanup paths (`relay/helper/stream_scanner.go:52-57`, `middleware/body_cleanup.go:11-21`).
- Request decompression applies post-decompression max-size enforcement (`middleware/gzip.go:31-70`).
- `STREAMING_TIMEOUT` defaults to 300 seconds at environment initialization (`common/init.go:132-138`).

## Verification Evidence

PASS — targeted task CAS tests:
```text
go test ./model -run 'TestUpdateWithStatus|TestSnapshot' -count=1
ok   github.com/QuantumNous/new-api/model 0.381s
```

PASS — targeted async task billing tests:
```text
go test ./service -run 'Test(RefundTaskQuota|Recalculate|CASGuarded|NonTerminal|Settle_)' -count=1
ok   github.com/QuantumNous/new-api/service 1.776s
```

MIXED — focused stream/body tests:
```text
go test ./relay/helper ./relay/common ./middleware ./common -run 'Test(StreamScannerHandler|StreamStatus|Body|RequestBody|Gzip|Decompress|Anonymous)' -count=1
```
One run failed in `relay/helper` with `panic: non-positive interval for NewTicker` while global `constant.StreamingTimeout` was restored to a zero pre-init value by concurrent tests. A narrower rerun of the implicated stream tests passed:
```text
go test ./relay/helper -run 'TestStreamScannerHandler_PingSentDuringSlowUpstream|TestStreamScannerHandler_PingInterleavesWithSlowUpstream|TestStreamScannerHandler_StreamStatus_Timeout' -count=1
ok   github.com/QuantumNous/new-api/relay/helper 12.670s
```
And non-helper body/status packages passed:
```text
go test ./relay/common ./middleware ./common -run 'Test(StreamStatus|Body|RequestBody|Gzip|Decompress|Anonymous)' -count=1
ok relay/common; ok middleware [no tests to run]; ok common [no tests to run]
```
Treat the first failure as a validation gap/flakiness/config-hardening signal, not as a separate launch-blocking stream finding.

FAIL — package sweep for reliability-related packages:
```text
go test ./common ./model ./service ./relay ./controller ./middleware -count=1
ok common/model/service/relay/middleware; FAIL controller
TestListModelsTokenLimitIncludesTieredBillingModel failed; emitted sql: database is closed noise.
```

FAIL — task/billing insert/settle pattern test command still hits existing controller failure:
```text
go test ./controller ./service ./model -run 'Task|Billing|Insert|Settle|Reconcile' -count=1
FAIL github.com/QuantumNous/new-api/controller: TestListModelsTokenLimitIncludesTieredBillingModel
ok github.com/QuantumNous/new-api/service
ok github.com/QuantumNous/new-api/model [no tests to run]
```

FAIL — full backend suite/typecheck equivalent:
```text
go test ./... -count=1
FAIL github.com/QuantumNous/new-api [setup failed]: main.go:44:12 pattern web/classic/dist: no matching files found
FAIL github.com/QuantumNous/new-api/controller: TestListModelsTokenLimitIncludesTieredBillingModel
FAIL github.com/QuantumNous/new-api/relay/channel/claude: file-content conversion tests
other listed packages mostly passed, including relay/helper in that full-suite run.
```

FAIL — static check substitute:
```text
go vet ./common ./model ./service ./relay ./relay/helper ./relay/common ./middleware
common/custom-event.go:60,73,75,78 copy-lock warnings for common.CustomEvent containing sync.Mutex
```

FAIL — frontend typecheck/lint required by generic verification gate but blocked by missing dependencies in this checkout:
```text
cd web/default && bun run typecheck
error TS2688: Cannot find type definition file for 'node'
... cannot find @rsbuild/core, @rsbuild/plugin-react, @tanstack/router-plugin/rspack ...
```
```text
cd web/default && bun run lint
/bin/bash: eslint: command not found
error: script "lint" exited with code 127
```

## Gaps / Unknowns

- No live DB matrix was run for SQLite/MySQL/PostgreSQL; cross-DB review was static only.
- No live Redis outage/drift simulation was run; Redis degraded-path findings are source-level.
- No end-to-end upstream video provider calls were run; async findings are based on local control-flow and tests.
- Existing full-suite/build failures may hide additional reliability regressions until fixed.
- The focused stream test panic was not consistently reproducible; add a code guard for non-positive `StreamingTimeout` or de-parallelize global-timeout tests if CI reproduces it.

## Delegation / Coordination Evidence

Subagents spawned: 2 verifier probes.
- Original required probe `019f0c06-a95d-7590-9c68-c84693415250` errored with context-window exhaustion; no findings relied on it.
- Replacement verifier probe `019f0c0a-8a32-79f2-b8a1-126b50928526` completed and confirmed P0/P1/P2 source evidence; its correction that the focused stream failure should be treated as validation gap, not an EOF/DONE finding, is integrated above.

Worker-3 handoff: received mailbox reports that worker-3 completed reliability report at the leader audit path, but task 3 was locked to worker-1 claim. worker-1 marked both handoff messages delivered, ACKed worker-3, validated the report under worker-1 claim, and committed this worker-tree report for leader integration.

Coordination protocol: coordinated - checked inbox/task JSON, TEAM-TASK, approved ralplan handoff, worker-3 mailbox handoff, report path boundary, source/report edit boundary, and required delegation evidence before closing task 3.
