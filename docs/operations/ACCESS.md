# Access and permission baseline
Readiness is per AI client + identity + service + environment. Status: NOT_CONFIGURED, CONNECTED_UNVERIFIED, READ_VERIFIED, WRITE_VERIFIED (scoped), BLOCKED, NOT_REQUIRED. Record date, role/identity reference (no secrets), target, permitted capability and evidence. Connection alone does not prove edit or future access. Re-check changed/expired identities or scopes. Public read is not proof of authenticated write.
| Surface | Role / scope initial | Test |
|---|---|---|
| ChatGPT GitHub plugin | member's own identity, repository read; scoped write when required | read dev SHA; later approved test write |
| Git local | developer clone, own SSH/PAT | git status/fetch, no push required for read |
| n8n local | operator's own login | health + inventory |
| n8n GitHub credential | selected repo, Contents read, Issues write only when approved | read known file; separate write test |
| ChatGPT Figma plugin | actual member identity + chosen file | whoami / file read; edit separate |
| n8n Figma adapter | separate authorization, target file + supported capability | read then approved bounded write |
| Obsidian | own vault/path access, versioned Markdown | open known document |
| Coding runtime | isolated checkout and approved branch | read/build before any write |
| Supabase/notification | NOT_REQUIRED until defined | service-specific tests later |
Do not share tokens. Owner grants/revokes service permissions; AI cannot grant by text. Credentials and instance workflow IDs local. For team: separate developer lab, one designated dispatcher; no copied runtime DB across members. ChatGPT subscription does not grant an API key. No tunnel or public endpoint in reset.

Protocol 1.1: S04/S05/S06 separate connector, runtime read and scoped write evidence; a manually created probe does not verify ChatGPT write. Optional adapters remain NOT_REQUIRED until task needs them. Use per-environment report template; no global credential record.
