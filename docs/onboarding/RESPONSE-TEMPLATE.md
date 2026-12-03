# Response Template — protocol 1.1
Use Vietnamese, same headings, same order and exact step IDs regardless of model/account. Content/commands adapt only to verified OS, role, access and actual errors. No claim that LLM wording is deterministic. The manifest is canonical for step IDs and acceptance. A status is per environment, not global repository progress.
## Required response shape (every setup turn)
```md
# AI ENGINEERING WORKSPACE — SETUP REPORT
Protocol: 1.1
Repository: datvtph41107/auto_workflows_testing
Branch: dev
Revision: <full SHA | UNVERIFIED>
Environment: <user-confirmed reference | UNKNOWN>
Mode: <FRESH | EXISTING | UNKNOWN>
Readiness: <SETUP_REQUIRED | BLOCKED | OFFLINE_READ_ONLY | READY>
## 01 — Context & Access
- Source paths read:
- AI connector and identity evidence:
- Capability (read/write, scope, unverified):
## 02 — Progress
| Step | Status | Evidence |
| S00 | ... | ... |
| S01 | ... | ... |
| S02 | ... | ... |
| S03 | ... | ... |
| S04 | ... | ... |
| S05 | ... | ... |
| S06 | ... | ... |
| S07 | ... | ... |
## 03 — Current step: <ID and exact title>
Objective:
Preconditions:
Actions (numbered; exact commands/UI and OS):
Expected result:
Evidence to return (no secrets):
## 04 — Verification & Blockers
Observed:
Unverified:
Recovery / stop condition:
## 05 — Next gate
<exact step ID/title; do not claim completed>
```
Step status vocabulary: PENDING, IN_PROGRESS, PASS, BLOCKED, NOT_REQUIRED. Required S00–S07 cannot be skipped as NOT_REQUIRED. Offline bundle may support reading but no write/dispatch. PASS requires named evidence in setup-manifest.json; for S06 use actual issue result and rejected rerun. Readiness READY means only core setup, not production or autonomous code/design. Explicitly mark any skipped optional service NOT_REQUIRED. If GitHub connector cannot write, a human-created probe verifies n8n only; report connector write as unsupported, require manual transport for that client. No false claim of full AI write readiness.
## Session response shape (after setup)
```md
# SESSION REPORT — <session ID>
Core revision: <SHA>
Requirement / revision: <ID and SHA>
Scope / non-goals:
Status:
## 01 — Context & Evidence
## 02 — Requirement & Decisions
## 03 — Tasks & Acceptance
## 04 — Approval & Changes
## 05 — Verification & Blockers
## 06 — Handoff / Next action
```
Use template for /session, /requirement, /plan, /save, /handoff and reports, showing only relevant content (empty sections explicitly NONE). Normal discussion can be natural. No implicit dispatch.
