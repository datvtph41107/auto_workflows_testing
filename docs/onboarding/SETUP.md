# SETUP-001 — Canonical runbook (protocol 1.1)
Use manifest IDs and RESPONSE-TEMPLATE.md. For clean machine or existing environment. This replaces the old reset gate for a fresh environment; do not delete existing data automatically. The user explicitly controls removal; backup outside any directory/volume being removed. Never prune shared Docker resources or delete unrelated projects.
## S00 — Bootstrap & AI Client
Use START.md, resolve dev SHA and read manifest and mandatory files at that SHA. Settings > Plugins > GitHub (or Apps depending UI), connect with own GitHub account, select this repository, grant only required access. Test actual tool read of ref and START.md; if missing, use public repository for documentation or clone and make context after S02; mark connector unverified. Do not assume write support; use explicit approved issue test in S06. Figma optional. Official: https://help.openai.com/en/articles/11145903-connecting-github-to-chatgpt and https://help.openai.com/en/articles/20001495-managing-app-permissions-in-chatgpt.
## S01 — Local prerequisites
Reference environment Windows + Ubuntu WSL2; ask OS only if unknown and needed. In PowerShell check wsl --status and wsl -l -v. If Ubuntu not installed, use wsl --install -d Ubuntu and restart if requested. Install Docker Desktop for Windows from https://docs.docker.com/desktop/setup/install/windows-install/ if absent; use WSL2 engine and Settings > Resources > WSL Integration > Ubuntu. Start Docker Desktop. Do not install second Docker Engine inside WSL if using Desktop. Alternative native Linux: https://docs.docker.com/engine/install/ubuntu/ and Compose plugin; adapt OS.
In Ubuntu:
```bash
sudo apt update
sudo apt install -y git python3 make curl
git --version
python3 --version
make --version | head -n 1
curl --version | head -n 1
docker --version
docker compose version
docker info --format '{{.ServerVersion}}'
```
Only install missing packages. No Node/Go/OpenAI API dependency for core setup. Docker info must succeed; if daemon inaccessible, check Desktop/integration or native daemon, not chmod socket.
## S02 — Clone & validate baseline
Fresh WSL:
```bash
mkdir -p ~/projects
cd ~/projects
git clone --branch dev https://github.com/datvtph41107/auto_workflows_testing.git
cd auto_workflows_testing
git status --short --branch
git rev-parse HEAD
make verify-baseline
```
If directory exists, do not clone over it or delete; inspect status, on clean dev use git fetch origin && git merge --ff-only origin/dev. If SHA differs from S00, refresh manifest and review. Public clone proves public read only. Local push auth not required for initial setup.
## S03 — Start runtime & owner
```bash
docker compose config --quiet &&
docker compose up -d &&
make wait-ready &&
docker compose exec -T n8n n8n --version &&
make workflows
```
`make health` checks liveness; `make readiness` checks database readiness once; `make wait-ready` waits up to a 120-second startup budget. Do not run database-dependent CLI before readiness HTTP 200. If startup fails, inspect `docker compose logs --tail=150 n8n`; do not reset volumes or modify SQLite as routine recovery.
Pinned n8n 2.49.9; open http://localhost:5679. On new volume create owner with user's own email/password; existing login reuse. Never share owner password. Fresh inventory must be empty before imports; if existing, inspect known definitions and archive/delete old labs only with explicit scope. Do not use down -v as routine setup. No public tunnel. If port conflict identify process, don't kill unrelated services.
## S04 — GitHub access & credentials
ChatGPT connector, local Git and n8n are separate. For n8n create fine-grained PAT: https://github.com/settings/personal-access-tokens/new ; correct resource owner, only auto_workflows_testing, short expiry, Contents Read-only, Issues Read and write (for S06 only; alternatively add then), Metadata automatic. Owner approval may be needed; if fine-grained collaborator restrictions block access, report and request repo-owner-approved credential, no broad classic token by default. In n8n Credentials > Add credential > GitHub API > Access Token; paste locally, save. No secrets in chat/export. Verify intended identity via provider UI; credentials test alone not evidence for target operations. Official https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens and https://docs.n8n.io/integrations/builtin/credentials/github/.
## S05 — Read-only workflow
From repo root make import-new FILE=workflows/setup-read.json ONLY if name missing in make workflows; or GUI import. Open SETUP-READ — GitHub Readiness, choose existing GitHub API credential in both HTTP Request nodes, leave unpublished. Execute manually once. Last node outputs read_verified, revision, path START.md, blob_sha, size_bytes, execution_id. AI independently reads Git tree at returned revision and compares blob SHA and size. Public read alone doesn't prove authenticated identity; report scopes separately.
## S06 — Scoped round-trip
Only after human explicitly authorizes a new synthetic issue. Generate unique 32 lowercase hex nonce (python3 -c "import secrets; print(secrets.token_hex(16))"). Determine actual GitHub issue author login; don't guess. AI creates issue if write tool exists and permission granted, otherwise human creates it and AI reports connector write unverified. Title exactly [SETUP-ROUNDTRIP] NONCE; body exactly four lines replacing NONCE:
```text
workspace-readiness-v1
nonce: NONCE
action: setup.probe
Only close this synthetic probe after verifying exact title, body and author.
```
No extra trailing newline (if GitHub stores one, inspect actual body and correct before run). Record issue URL/number, nonce and actual author. Never reuse historical Issue #1. Import workflows/setup-roundtrip.json once, bind same credential to Read Approved Probe and Close Exact Probe; configure Probe Configuration Code constants issueNumber (numeric), nonce, expectedAuthor. Inspect the exact issue before manual Execute. No schedule/publish, no concurrent runs or external issue edits during probe. Guard checks exact title/body/author/open state, then closes only that issue with nonce and execution ID. Verify issue via connector or browser. Re-run manual once: must fail before PATCH because issue closed; verify no new modification. Never reopen same probe. GitHub edit is not CAS; this one-off test is not a production queue. If failure, do not retry blindly; inspect issue state.
## S07 — Readiness & session
Run make doctor (including database readiness), check workflow list and last result; use RESPONSE-TEMPLATE.md. Required gates all evidence PASS to declare READY for core lab; missing AI write capability is a disclosed manual-only transport restriction, not proof of automatic dispatch. For team record per environment, never share credentials, only one designated dispatcher later. Verify session template with two independent draft IDs and same pinned core; no mutation until /save. Optional Figma/coding/Obsidian/Supabase/notification NOT_REQUIRED until separate capability is requested. Next SESSION-001 per TODO. No paid API. No scheduled job or code/design execution in these workflows.
