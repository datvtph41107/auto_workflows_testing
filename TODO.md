# TODO — Baseline 1.1
Current phase: SETUP-001 / REQ-004. Per-environment gates belong to each member, not global checkmarks.
- [x] CORE: portable baseline and reset history (559135b).
- [x] SETUP: START, manifest, fixed response template, detailed clean-machine runbook, static verifier and two manual workflow definitions.
- [ ] S00 fresh chat bootstrap test with same template.
- [ ] S01 prerequisites, S02 clone/verify, S03 runtime and owner (fresh machine or existing).
- [ ] S04 actual scoped access, S05 read test, S06 round-trip and rejected rerun.
- [ ] S07 readiness report; independently test second chat/account.
- [ ] SESSION-001 two independent sessions, inherited tasks, core-change review and contracts.
- [ ] ORCHESTRATE-001 trusted approval, claim/dedup, routing, actual automatic feedback.
- [ ] SERVICES-001 coding/Figma/Obsidian/data adapters when requirements and permissions verified.
- [ ] FEEDBACK-001 reporting, recovery, team onboarding.
Prior RESET-001 local cleanup unverified; fresh install is approved alternate path, not proof of deletion. No automatic dispatcher yet.

## ORCHESTRATE-001 — bounded runtime lab
- [x] Publish inactive fixed-batch lab source, test harness and runbook: [ORCHESTRATE-001](orchestration/ORCHESTRATE-001/README.md). Issues [#3](https://github.com/datvtph41107/auto_workflows_testing/issues/3) and [#4](https://github.com/datvtph41107/auto_workflows_testing/issues/4) are drafts at publication; 23 simulated tests passed.
- [ ] Operator preview, exact local approval, single scheduled dispatcher and verify feedback in live n8n; unpublish after completion.
- [ ] Durable atomic claim, trusted task approval, persistent state and service adapters (Figma, coding, data). Global dispatch remains disabled.
