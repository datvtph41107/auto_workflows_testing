# Community tool pilot — n8n-as-code
2026-12-02 | Status: selected for trial; not installed or connected yet.
ADR-002 stays in force: n8n GUI primary, code-assisted, explicit Git review. User asks to reuse community packages instead of maintaining equivalent tools.

## Research / choice
- https://github.com/EtienneLescot/n8n-as-code — CLI (n8nac), VS Code extension, TypeScript converter, explicit pull/push/conflict handling, skills. Best fit for workspace + source changes. https://n8nascode.dev/docs/usage/vscode-extension/ and https://n8nascode.dev/docs/getting-started/.
- https://github.com/czlonkowski/n8n-mcp — independent MCP tool server; node/schema search and validation without live instance; API credentials needed for workflow management. Consider only when agent needs live tools.
- https://github.com/czlonkowski/n8n-skills and https://github.com/n8n-io/skills — agent guidance, not runtime. Prefer official skills when using native n8n MCP; do not install overlapping packs blindly.
- https://github.com/n8n-io/n8n/tree/master/packages/%40n8n/workflow-sdk — official programmatic builder; separate from live sync. Not needed now.
No runtime compatibility test yet. Upstream docs are current, not guaranteed against installed 2.49.9. No deletion of existing scripts, source formats or Docker changes.

## Pilot (one existing unpublished lab workflow, read-only)
1. In n8n Settings > n8n API create short-lived key for pilot, scopes workflow:list, workflow:read initially; add only necessary read/list scopes if environment discovery needs them. No write/delete/activate scopes. Docs https://docs.n8n.io/api/authentication/. Key stays on user's machine. Never send in chat or commit.
2. Install VS Code extension from https://marketplace.visualstudio.com/items?itemName=etienne-lescot.n8n-as-code. Record installed version. Open isolated ignored folder exports-private/n8nac-pilot as workspace (avoid generated AGENTS.md/config changing repo). n8n: Configure > Enter URL and API key > http://localhost:5679; select existing project and workflows path workflows/. Keep native MCP assist disabled. Do not create managed instance or tunnel.
3. Refresh sidebar; pull only LAB-002 CLI Check (or equivalent unpublished copy) by its existing ID. Inspect generated TypeScript and compare nodes, expressions, connections against original. No push. Verify GUI still unchanged. If API permission error, inspect exact failing endpoint before adding minimum read scope. Do not grant full access merely to satisfy setup.
4. Report installed version, sidebar/list result and generated file path; no secrets. If pull and fidelity pass, evaluate a controlled change on the unpublished test copy with narrowly scoped write key in separate step; check conflict and rollback before adopting. Do not push published workflow: upstream CLI docs warn API update may republish on n8n 2.x; draft handling needs verification. https://github.com/EtienneLescot/n8n-as-code/blob/main/packages/cli/README.md.
5. If trial succeeds, decide canonical snapshot format per workflow (JSON vs TS), integrate only useful package capabilities, retire redundant homegrown helpers based on evidence. No duplicate authoritative definitions. Revoke pilot key when done.

M03.01 remains current business task; pilot is supporting activity, not new architecture phase. No need to block normal GUI testing on tool adoption.
