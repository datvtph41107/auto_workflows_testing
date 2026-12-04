# TELEGRAM-001 — Independent Go service, bounded channel probe
Session S-20261204-telegram-001; base 5240ed969f568b5ce539d9cf4d5c82c3c3c32fee. Scope TG-01/TG-02/TG-03: single newly created dedicated bot, one private test channel, identity/permission verification, one exact synthetic text message and read-only n8n check. No paid broadcast, public endpoint, Supabase, additional DB, generic publishing, scheduler, Telegram inbound consumer or changes to DEPLOY-001/core. This is a separately built Compose project, not yet an automatic deployment target. No actual messages sent by committing this code.

## Responsibilities / trace
n8n or operator -> internal HTTP API -> Go service -> HTTPS Bot API -> channel.
- client.go: typed Telegram envelope, getMe/getChat/getChatMember/sendMessage, bounded response, timeout, no raw upstream errors or token logs; no paid broadcast.
- main.go: server, validated configuration, bearer auth, single fixed target, persistent one-shot claim, result.
- setup.py: local owner configuration, read candidate channel IDs using getUpdates once (no offset advance), verify private channel and rights; generates local key, never prints token. Do not use an existing bot with another polling/webhook consumer.
- compose.yaml: independent project, loopback 18082, existing shared Docker network, named volume for probe state. No Docker socket or changes to n8n.
- connection-check.json: manual read-only HTTP workflow (no secrets in source).

## Start (Ubuntu/WSL)
1. BotFather: /newbot; use a dedicated test bot. Create a private channel (no public username), add bot as administrator with Post Messages permission; post a manual synthetic message in the channel so getUpdates contains its ID. No real subscriber/customer data.
2. From repository root, fast-forward dev after reviewing changes; do not approve the new repo HEAD in DEPLOY-001 runner (unrelated service).
3. cd services/telegram
4. go test -v ./... && go vet ./...
5. python3 setup.py configure
   Paste token only into hidden local prompt, choose the actual private channel ID. .env is ignored and mode 0600; never share it, raw docker inspect/config output, credential exports or tokens. Docker operators can read container env; trust only the local admin. If no channel IDs appear, post a new manual message and rerun configure. If webhook/another consumer conflicts, stop; do not delete webhook or discard updates. No config overwrite.
6. docker network inspect auto-workflows-testing_default --format '{{.Name}}'
   ss -ltn | grep -E ':18082\b' || true
   If port in use stop and inspect. Existing network required.
7. docker compose config --quiet && docker compose up -d --build
8. curl -fsS http://127.0.0.1:18082/health
   python3 setup.py check
   python3 setup.py status
   Expected health ok; bot_id, username, chat_id and can_post true; status not_attempted. Do not share actual private identifiers if unnecessary.
9. Only after confirming the private test channel and text, run python3 setup.py send and type SEND. Exact message: Telegram Service — controlled lab probe v1.
   Expected sent, chat_id, message_id. Visually confirm one post. Then python3 setup.py status. A second send (if explicitly chosen as test) must be blocked with HTTP 409 and no second post. Do not reset/delete the state volume. If an error or timeout occurs after claim, status attempted_outcome_unknown; manually inspect channel, no blind retry. A crash between claim and send can lose the attempt; this is not exactly-once. A successful Telegram response followed by disk failure also requires reconciliation. Do not change bot/channel while keeping the same deployment/state.
10. From repo root make workflows; import once if absent:
    make import-new FILE=services/telegram/connection-check.json
    Open TELEGRAM-001 — Connection Check in n8n, choose HTTP Header Auth credential, header name Authorization and value Bearer <INTERNAL_API_KEY from local .env>. Only copy internal key locally; never use bot token in n8n. Manual Execute only. Expect can_post true. Do not Publish, no schedule or write path in this workflow.

## HTTP contract
GET /health -> process liveness only; GET /bot/check -> identity and target rights; GET /posts/probe -> local record; POST /posts/probe body {"confirm":"telegram-probe-v1"} -> one attempt. All except health require Authorization: Bearer <local key>. No arbitrary text or target. All other routes unsupported. 401 unauthenticated, 400 invalid input, 409 previously claimed, 502 upstream check/send failure, 503 local state failure. The private-channel property is verified during configure; runtime checks exact configured numeric channel ID and posting rights, not current privacy or membership. Keep dedicated channel private. Shared network is trusted local lab, HTTP not TLS; do not expose externally. Anyone with the internal key can invoke the fixed probe, so withhold it from untrusted callers. One service instance and retained state volume only.

## Requirements & acceptance
TG01 identity getMe, TG02 exact channel and permissions, TG03 one explicit probe and message ID, TG04 n8n read-only access. Future: generic content contract with approval, per-job idempotency, persistence/reconciliation, scheduler, inbound commands, multi-bot and controlled auto deployment. Do not conflate liveness with Telegram connectivity. No retries or paid features enabled.

## Evidence / limits
Go 1.23.2 local go test (four subcases success, denied, malformed upstream response called timeout, wrong chat; auth/invalid payload/duplicate/reconstructed service checks), go vet and go build passed with mock HTTP server. No actual network timeout test, real Telegram, Docker image build, volume initialization, setup helper, n8n import or live send verified by assistant. Verify on local machine. State file is not a general job store. A named volume must be preserved; never docker compose down -v. Stop with docker compose stop (retains state), start with docker compose up -d. No automatic retry. Docker base image tag needs pull on first build.

Sources: https://core.telegram.org/bots/api#getme ; https://core.telegram.org/bots/api#getchatmember ; https://core.telegram.org/bots/api#sendmessage ; https://core.telegram.org/bots/api#getupdates ; https://docs.docker.com/compose/how-tos/networking/

## TG-04 extension
The earlier scope/evidence above describes the original probe. See [TG-04](TG-04.md) for the new dynamic API, manual workflow, revised privacy check, credential permissions and acceptance procedure. Existing probe state is retained.

## TG-05 extension
See [TG-05](TG-05.md) for the read-only publishing history and reporting workflow. Existing dynamic receipts and probe state are preserved.

## TG-05.05 extension
See [Message management](TG-05-management.md) for editing/deleting previously published dynamic lab posts, operation receipts and separate manual acceptance. Publishing history continues to report original sends; management state is separate.
