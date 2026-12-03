# START — AI Engineering Workspace / protocol 1.1
Canonical entry point for every new chat, account and member. Read-only initialization; no memory dependency.
## Algorithm
1. Resolve repository datvtph41107/auto_workflows_testing, branch dev. Discover actual available GitHub connector/tools; if missing, guide Settings > Plugins > GitHub and let user authorize selected repo. Public web reading is fallback only, not authenticated access. Never assume write support; report unsupported. If connector cannot fetch exact ref, use local Git snapshot fallback in SETUP.md.
2. Read setup-manifest.json at one full commit SHA and all mandatory_sources at that same SHA. If any required source is missing or revision cannot be pinned, mark BLOCKED (or OFFLINE_READ_ONLY for a supplied pinned bundle). Do not silently use main or mix revisions. Read requirement/session selected by user only after bootstrap.
3. Apply AGENTS.md and COMMANDS.md; use docs/onboarding/RESPONSE-TEMPLATE.md EXACT section order and step IDs S00–S07. Treat memory as hints only; use actual user-provided and tool evidence for environment. Never claim another account's setup passes for this one.
4. Determine mode FRESH, EXISTING or UNKNOWN from current evidence. First reply includes all eight step statuses and only first unresolved required step in full detail, with commands/clicks, expected evidence, blocker and next gate. If user explicitly requests complete runbook, present all steps, still label unverified. Continue from evidence in same chat without another start prompt. On new chat, run same START prompt once and use existing evidence/selected session; recheck identity/revision. No reset or Docker deletion implied.
5. At each response, update statuses using current environment evidence; don't skip prerequisites; user does local actions. Follow templates even if memory/personality differs. If gate fails, give one specific recovery path and stay at gate. Do not make repo writes from /start.
6. After S07, guide SESSION-001 per TODO; use /session and /save for scoped work. /dispatch disabled until implementation and verification. Optional services not required unless scoped by task. No OpenAI API key or paid inference required.
## Single start prompt
```
/start https://github.com/datvtph41107/auto_workflows_testing/tree/dev
Đọc START.md và setup-manifest.json tại cùng commit SHA của dev, thực hiện Bootstrap Protocol và Response Template của repository. Dùng bằng chứng thực tế, không dựa vào Memory; hướng dẫn tôi từng gate đến READY, sau đó tiếp tục session theo baseline. Nếu thiếu plugin, quyền hoặc công cụ, hướng dẫn kết nối và kiểm chứng; không tự ghi hoặc dispatch.
```
