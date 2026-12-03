# RESET-001 — Clean runtime without deleting environment
Scope: the seven known old lab workflows only. Before deletion check make workflows and GUI (including archived entries); stop schedules/unpublish old workflows, ensure no running executions. Unknown workflows: do not delete blindly. Delete child WF-01 after WF-02.
## Optional recovery backup (strongly recommended)
n8n deletes execution history when workflow is deleted. Keep private offline full volume backup before deletion if history/recovery is important. Stop runtime first, and keep the archive private (contains sensitive settings/credentials). From repo root:
```bash
mkdir -p exports-private
chmod 700 exports-private
docker compose stop n8n
docker compose run --rm --no-deps -T --entrypoint sh n8n -c 'tar -czf - -C /home/node .n8n' > exports-private/n8n-before-reset.tar.gz
chmod 600 exports-private/n8n-before-reset.tar.gz
tar -tzf exports-private/n8n-before-reset.tar.gz >/dev/null
docker compose up -d
make wait-ready
```
Check archive command success, file non-empty and tar integrity before deleting. Restore is not tested; do not upload archive. For definition-only recovery use GUI Download for each workflow (ignored exports-private) or prior Git definitions; this does not preserve execution history/credential bindings. No down -v.
## GUI delete
Overview → Workflows. Unpublish if published; use row/editor ... menu → Archive if required → filter Archived → Delete, confirm name. UI labels may vary. Delete whole workflow, not just Canvas nodes. Known names: LAB-001 Manual Data; LAB-001 Import Check; LAB-002 CLI Check; Engineering Intake v0.1; WF-00 — GitHub Bridge Probe; WF-02 — AI Requirement Review; WF-01 — Project Context. Keep credentials, owner account, volume. Do not close/delete GitHub issue or Figma files.
## Gate
```bash
make health
make workflows
git status --short --branch
```
Expected health ok and no workflow rows (also check archived filter), credentials/account still accessible. Send evidence without secrets. If other workflows exist, report and decide scope. No import/publish new workflows. Next SETUP-001 fresh chat bootstrap. Backup/cleanup not executed by assistant.

## Fresh installation alternative (ADR-004)
For a machine intentionally reset by its owner, use START.md and S01–S03. Do not require old workflow/credential preservation or old backup when user explicitly chooses fresh environment, but warn that deleting volume destroys local history/settings/credentials; save any needed archive outside deletion scope. Never recommend global Docker prune, deleting unrelated resources, or deleting local source before checking uncommitted work. Fresh gate verifies initial inventory empty, not prior deletion.
