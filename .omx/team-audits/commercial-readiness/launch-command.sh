#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C LANG=C LC_CTYPE=C
export PATH="/Users/libo/.omx-runs/run-20260626155429-eff7/.omx/runtime/bin:/usr/local/bin:/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin:$PATH"
cd "/Users/libo/Work/projects/code/tools/new-api-team-audit-worktree"
echo "[leader] PWD=$PWD"
echo "[leader] TMUX=${TMUX:-}"
echo "[leader] tmux=$(tmux -V)"
echo "[leader] omx=$(command -v omx)"
echo "[leader] git-status=$(git status --short | wc -l | tr -d ' ') dirty-lines"
omx team 4:code-reviewer "READ-ONLY system-only commercial readiness audit for new-api. Use .omx/team-audits/commercial-readiness/TEAM-TASK.md and .omx/context/team-commercial-readiness-audit-20260628T015857Z.md. Four lanes by worker identity: worker-1 security; worker-2 billing; worker-3 reliability; worker-4 frontend-CI. No source/business edits; report only to .omx/team-audits/commercial-readiness/*.md with P0/P1/P2, evidence file:line, fix direction, validation, gaps." 2>&1 | tee "/Users/libo/Work/projects/code/tools/new-api-team-audit-worktree/.omx/team-audits/commercial-readiness/team-launch.log"
echo "[leader] omx team command returned: ${PIPESTATUS[0]}"
exec zsh -l
