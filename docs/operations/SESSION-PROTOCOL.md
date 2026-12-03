# Session protocol v1
A chat is an interaction surface, not canonical session storage. Each session ID S-YYYYMMDD-short-slug (ensure unique) maps to docs/sessions/<id>.md, based on .agent/SESSION-TEMPLATE.md. Record project/actor, environment reference, full core SHA, requirement ID and revision, scope, non-goals, evidence, decisions, tasks, approvals, status and next action. No credentials/raw chat/private data in public repository. Separate chat can resume by ID, not by implicit memory.
## Lifecycle
/start (or /init alias) → /session → discussion → /requirement → /plan → /review → human decision → /save → /dispatch (future) → execution evidence → /report → /handoff.
Session draft stays in chat until /save. Approved snapshots recorded in Git, later revisions via focused commit; do not overwrite history or silently change approved scope. Concurrent changes: refresh HEAD and review diff, stop if conflict. Session completion means verified criteria or explicit blocked/closed status, not all proposed tasks done.
## Core vs child
Core change (requirement, architecture, commands, permission policy, shared contract) must be separate change proposal referencing prior revision, impact on current sessions, compatibility, migration, rollback, owner approval and reviewed commit. Existing sessions stay pinned until deliberate rebase/reapproval. Subtask references parent requirement and session, allowed action, target, acceptance and approved revision; it cannot increase permissions, modify core or spawn unrestricted tasks. Approval is a trusted human action bound to exact scope/revision, not JSON boolean. Until dispatcher phase, no machine authorization claim.
## History
TODO/HANDOFF are indexes of current phase; per-session records retain decisions and evidence. Git commit records change history; Issue/PR/execution URLs link actual results. Do not duplicate full context in every record. No implicit trigger on /save.

Protocol 1.1: session responses use docs/onboarding/RESPONSE-TEMPLATE.md. In new chat re-bootstrap core at dev HEAD then load chosen session's pinned revision; do not silently rebase. No dispatch until gate implemented.
