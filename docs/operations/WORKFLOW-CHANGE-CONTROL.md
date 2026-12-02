# GUI ↔ Git — Workflow change control
Requirement DEV-01 | ADR-002 accepted 2026-12-02

| ID | Requirement | Acceptance |
|---|---|---|
| DEV-01.1 | n8n GUI is primary workspace | Operate existing workflow without importing/committing per execution |
| DEV-01.2 | Source-assisted change | Apply reviewed patch only when needed, compare current draft first |
| DEV-01.3 | Version meaningful changes | Download reviewed workflow, compare tracked definition, commit only intentional changes |
| DEV-01.4 | Runtime control | Draft vs published distinguished, no duplicate webhook route, explicit Publish |
| DEV-01.5 | Optional tools | CLI/fixtures/review helper available, no mandatory code-only path |

## A. Daily work in n8n
Open existing workflow; use Canvas, Parameters, Input/Output, Executions. Use test event for webhook; use an HTTP client to trigger it. Save and publish deliberately when intended. No need to export if nothing changed.

## B. GUI change to Git
After a meaningful change, test in GUI/HTTP; download saved workflow via ... > Download. Place raw JSON in ignored exports-private/; do not share/commit without inspection. For current credential-free lab:
```bash
python3 scripts/review-workflow.py exports-private/engineering-intake-raw.json workflows/engineering-intake.json
```
Read diff. No modification is made to either file. It ignores instance workflow/version metadata and active state for portable comparison, preserves nodes, connections, settings and non-empty nodeGroups, refuses non-empty tags/pinData/staticData, credential references and unknown top-level fields. It does NOT scan hardcoded secrets or prove runtime correctness. GUI may reassign node IDs or positions, which remain visible. After manual review, user can share sanitized export for AI to prepare a focused commit or edit tracked file directly. Do not commit raw export. If no changes, no commit. If Git and GUI both changed, compare and reconcile first; never import blindly.

## C. Git change to GUI
If current GUI draft differs from Git, export and review first. Small change: use GUI on existing workflow (preserve ID/history); source patch documents change. Larger change: import new blank copy only if useful, test it unpublished; do not publish duplicate webhook path, unpublish old only when ready to switch; preserve old and history. Verify post-change export matches intended definition and record actual output. No mandatory CLI import.

## D. M03.01 next
Open existing Engineering Intake v0.1 if already present; otherwise Import from File into new blank workflow from workflows/engineering-intake.json. Inspect nodes; select Receive Requirement, Listen for test event / Execute workflow, send fixture using Postman or curl test URL. Examine IF true and invalid branch separately (listen again if needed). When satisfied, optionally Publish locally to run eight HTTP cases in batch via make test-intake; alternatively test all cases manually, compare expected status/body. If no definition change, no export/commit needed. No external integrations yet.

## Verification of review helper
Identical definition with changed instance metadata/active, changed parameter, credential reference, non-empty pinData, unknown field: 5/5 synthetic local Python subprocess checks passed in assistant sandbox, both input files remained byte-identical. Actual GUI export and live workflow not tested by assistant. No change to Compose or workflow contract.
