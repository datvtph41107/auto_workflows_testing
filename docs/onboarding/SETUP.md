# SETUP-001 — New member / environment
Start after reset gate. New member: Git, Docker with Compose, Python3, make, curl. Clone dev if absent; existing clone fetch origin and merge --ff-only origin/dev on clean dev. docker compose up -d; make wait-ready; make workflows; make doctor. n8n local http://localhost:5679; create own owner only if fresh instance. Do not delete volume or share existing DB.
1. /init using .agent/BOOTSTRAP.md. Verify GitHub connector repo + SHA. If unavailable use make context and reviewed bundle; no dispatch from offline context.
2. Verify role/account/project for each required service according to docs/operations/ACCESS.md. Use existing valid credentials or create scoped ones; do not send keys into chat. Figma/Obsidian/Supabase/coding/notification are optional until their phase.
3. Readiness report: identity/environment, revision, tool, target, access status, evidence, blocker, next step. Re-check on changed account or permission. Do not mark write_verified based on read.
4. Build first new connectivity workflow only after readiness gate, one manual read test then bounded write and event test in later phase. No old workflow import.
