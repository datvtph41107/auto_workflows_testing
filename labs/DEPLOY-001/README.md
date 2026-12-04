# DEPLOY-001 — Chat-to-Backend runtime (candidate)
Session S-20261204-deploy-001. Base dev: e98fb6f8a8d15c8a3cd298f5931063237314b716. Isolated child lab, no edits to core, no global dispatcher enablement. Purpose: ChatGPT writes Go code to GitHub; local runner detects approved dev SHA, builds and verifies a loopback backend; n8n independently monitors health. No Supabase, IDE agent, public webhook, real production traffic or external messages. New code is an implementation candidate until approved and committed; do not deploy uncommitted code. Old ORCH-001 should be unpublished after verifying batch_complete and no queued/running jobs. Do not delete existing workflows or volumes.

## File responsibilities
- `backend/`: standard library Go HTTP service, `/health`, embedded commit revision, graceful shutdown, tests. Only the three fixed source files are built by the runner.
- `runner.py`: local CLI `approve`, `status`, `once`, `watch`. Local approval binds exact remote dev SHA. Each tick fetches a dedicated ref, and acts only on matching local approval not already attempted. `flock` prevents two local deployment loops. Persist result in ignored `exports-private/deploy-001/`. No GitHub issue command, credential, shell command or Docker socket passed to n8n.
- `monitor.json`: unpublished independent n8n workflow, manual or five-minute Schedule GETs `http://deploy001-backend:8080/health` on existing Docker network; validates health shape and revision format. No write nodes, no Telegram/Gmail credentials. This monitors runtime, it does NOT trigger deployment or verify an approved revision on its own. Compare its reported revision against local approval/result.
- `test_runner.py`: mocked runner policy and deployment lifecycle checks.

## Prerequisites (existing Ubuntu/WSL environment)
```bash
cd ~/projects/auto_workflows_testing
git status --short
git remote get-url origin
go version
python3 --version
docker info --format '{{.ServerVersion}}'
docker network inspect auto-workflows-testing_default --format '{{.Name}}'
make workflows
ss -ltn | grep -E ':(18080|18081)\b' || true
```
Expect clean repo, exact repository origin, Go >=1.23 (local toolchain), Python 3, Docker working, network exists, ports free. If ports occupied or container names collide, stop; do not stop other services. Existing setup/ORCH workflows remain untouched. The monitor relies on n8n being on this Docker network, and must be verified in GUI. No Docker daemon in assistant validation environment.

## After approved candidate is committed to dev
```bash
git pull --ff-only origin dev
cd labs/DEPLOY-001
python3 -B -m unittest -v test_runner.py
(cd backend && GOTOOLCHAIN=local GOPROXY=off GOWORK=off go test ./...)
```
Review the exact full commit SHA and source before approval. The local runner executes approved Go tests/build on the host (not a strong untrusted-code sandbox); only trust code reviewed by the owner. `approve` stores authorization locally; does not start deployment. `once` without matching approval must print `NO_ACTION`.
```bash
python3 runner.py once
# Replace the placeholder with the reviewed full SHA, never paste it literally.
python3 runner.py approve <reviewed-dev-commit-sha>
python3 runner.py once
python3 runner.py status
curl -fsS http://127.0.0.1:18080/health
```
Expected status `succeeded`, image ID and matching exact revision in both result and HTTP JSON. Candidate health check uses port 18081 before replacing active container on 18080. The Go binary builds without external Go dependencies; generated scratch image runs unprivileged, read-only, with resource limits. Existing active lab stays during candidate verification. Cutover is briefly interruptive; failed cutover attempts to restore previous healthy container. Live rollback and crash recovery not yet verified. No auto retry of failed revision; if leftover containers or running state after interruption, stop and inspect. Never blindly delete state or unrelated containers.

## Schedule and n8n monitor
After first deployment and approval verification, run `python3 runner.py watch` in one WSL terminal. Polls every 30 seconds, skips unapproved or already attempted SHA; exits on errors. A new exact SHA must be locally approved once; no unattended approval of new code yet. Ctrl+C stops polling, not the running backend container. Persistent runner service, trusted dynamic task queue, webhooks and automatic GitHub feedback are future work. Docker active lab restart policy is unless-stopped; actual machine boot behavior depends on Docker Desktop. Keep the existing Compose override for n8n when recreating it.

From repository root, check inventory and import monitor once only if absent:
```bash
make workflows
make import-new FILE=labs/DEPLOY-001/monitor.json
make workflows
```
Open `DEPLOY-001 — Backend Health Monitor`, execute manually. `Verify Health` must return `status: healthy`, `service: deploy001-backend`, exact runtime revision and an actual execution ID. If successful, Publish for five-minute health checks if desired; otherwise remain unpublished. HTTP errors appear as failed executions; no notification/error recovery implemented yet. Check the reported SHA against `runner.py status` and `/health`. The health URL uses the internal container name; GUI manual execution may fail until the network is available. No public exposure.

## Next acceptance
1. Actual Docker build, candidate HTTP response, active HTTP response and n8n monitor output.
2. Approve a second reviewed code revision; `watch` picks it up without pressing Execute or running a build manually. Confirm exact new SHA and old service availability during candidate verification.
3. Verify failed candidate and rollback on synthetic lab revisions with separately approved test scope. Verify recovery and runner lifetime before production.
4. Later independent Telegram workflow (test channel + explicitly approved message) and Gmail workflow (draft then explicitly approved send), then integrate with deployment events. No Facebook API or credentials at this stage.

## Verification in assistant environment
Go tests, real Go HTTP response/embedded revision, graceful SIGTERM, 9 Python mocked runner tests and 4 mocked n8n Code node cases passed. Initial process check on port 8080 failed because that sandbox port was already in use; resolved by optional HTTP_ADDR and reran on an ephemeral loopback port. Docker/n8n and Windows/WSL live deployment not tested here. No GitHub write or external message sent. Candidate is not a production-ready deployment system or an authorization mechanism for arbitrary code.
