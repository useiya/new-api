# Deep Interview Snapshot: Channel Status And User Actions

## Task Statement

Add two new feature areas:

1. Channel status UI based on the provided reference screenshots.
2. User list operation updates: expose quota adjustment as a non-collapsed action and add a user detail dialog with tabs.

## Desired Outcome

Provide a compact, operational channel status view for enabled channels, split into GPT and Anthropic sections, with quick time filters. Improve user list operations by making quota adjustment directly available and adding a detail dialog with basic info and consumption statistics.

## Stated Solution

- Channel status cards titled by channel name.
- Show first token latency, recent timing, availability/success rate, success counts, and compact history bars.
- Add quick filters: 1 hour, 3 hours, 1 day, 7 days, 15 days.
- Only enabled channels are included.
- User list action area:
  - Move "Adjust quota" out from edit so it is directly available and not hidden in collapsed actions.
  - Add "View details".
  - Details dialog tabs:
    - Basic info
    - Consumption statistics with 24 hours, today, 7 days, 14 days, 30 days filters.

## User-Confirmed Constraints

- Data source must be existing logs / real request statistics.
- Do not actively probe upstream providers.
- A derived statistics table is allowed, but it must be generated from logs.
- "First token latency" should remain as the label because logs contain first token / first response timing.

## Known Facts / Evidence

- `service/log_info_generate.go` writes `other["frt"]` from `relayInfo.FirstResponseTime - relayInfo.StartTime`.
- `model.Log` stores request logs with fields including `Type`, `ModelName`, `Quota`, `PromptTokens`, `CompletionTokens`, `UseTime`, `IsStream`, `ChannelId`, `Group`, and `Other`.
- `model.PerfMetric` exists as an aggregate model with `TtftSumMs` and `TtftCount`, but it is currently model/group bucket based rather than channel based.
- Dashboard sections currently include `overview`, `models`, and admin-only `users` in `web/default/src/features/dashboard/section-registry.tsx`.
- Usage logs have been split into consume and other logs via `web/default/src/features/usage-logs/section-registry.tsx`.
- Existing user quota action implementation exists in `web/default/src/features/users/components/user-quota-dialog.tsx` and API helpers in `web/default/src/features/users/api.ts`.

## Unknowns / Open Questions

- Where should the new "Channel Status" feature live in navigation:
  - as a new dashboard tab/section,
  - as a separate sidebar page,
  - or inside an existing overview/status area.
- Whether channel status is admin-only or visible to all console users.
- Exact failure/success definition for channel status:
  - consume logs only,
  - include error logs,
  - infer success from consume log rows and failure from request-mode error logs.
- Whether derived statistics should be computed on read from logs or persisted as a new aggregate table.

## Likely Touchpoints

- Backend:
  - `model/log.go`
  - `model/perf_metric.go`
  - `service/log_info_generate.go`
  - dashboard or performance controller/router files
- Frontend:
  - `web/default/src/features/dashboard`
  - `web/default/src/features/users`
  - `web/default/src/features/usage-logs`
  - navigation/section registry files

## Prompt-Safe Summary Status

not_needed
