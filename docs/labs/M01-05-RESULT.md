# LAB-001 — M01.05 observed evidence and acceptance correction

Date: 2026-12-02. Source: learner-pasted local terminal and node output; no direct access to local runtime.

Runtime: n8n 2.49.9, GET /healthz HTTP 200 OK, {"status":"ok"}, Date 07:59:51 GMT. Owner/workspace previously reported. M01.02 accepted on supplied evidence.

Learner reports 10/10 M01.05 actions performed, including error probe, restore, history and save. Only one node output supplied, not separate A/B/failure/recovery results; execution ID and exact expression configuration absent.

Normalize Work Item: Success in 8ms, 1 item:
```json
[{"title":null,"status":"pending","source":"manual","label":"[pending]Second request"}]
```
Expected normal case: title "Second request", label "[pending] Second request". Observed result demonstrates null title despite Success; label missing space. Cannot determine whether this was the failure probe or restored run. Normal acceptance and deliberate failure not verified.

## Source findings
Read exact tag n8n@2.49.9 via GitHub:
- https://github.com/n8n-io/n8n/blob/n8n%402.49.9/packages/workflow/src/expression.ts#L1068-L1070 : legacy result returns null when not ok and no thrown error.
- https://github.com/n8n-io/n8n/blob/n8n%402.49.9/packages/workflow/src/expression.ts#L1082-L1110 : evaluateLegacy classifies errors; not all become thrown errors.
- https://github.com/n8n-io/n8n/blob/n8n%402.49.9/packages/nodes-base/nodes/Set/v2/helpers/utils.ts#L161-L172 : validateEntry accepts undefined/null for node typeVersion >=3.2.
- https://github.com/n8n-io/n8n/blob/n8n%402.49.9/packages/nodes-base/nodes/Set/v2/manual.mode.ts#L233-L244 : assignments prepared and thrown errors handled.
These mechanisms explain plausibility; exact engine/branch and node typeVersion not verified without export/trace. Do not generalize all expression errors to null. No label root cause established.

## Decision: bounded corrective exercise M01.05a
Do not treat success as data correctness. Restore Normalize title = {{ $json.title.trim() }} and label = {{ '[' + $json.status + '] ' + $json.title.trim() }}. Verify upstream JSON and expression preview. Expected normal A and B as M01-05.md. Add IF after Normalize, named Validate Work Item. Boolean Expression {{ typeof $json.title === 'string' && $json.title.trim().length > 0 }}; operation is true. True output ends (no external effects); false connects Stop And Error, Error Message Fixed: LAB-001: title must be a non-empty string. Keep On Error Stop Workflow. This validates title only, not full schema. Test A/B with title values, then set Normalize title expression to {{ $json.missing_title.trim() }}; if node outputs null, false branch must fail; if expression already throws, record it and separately set title expression {{ null }} to exercise guard. Restore valid expression, run and save. No publish. Record actual outputs/IDs and true/false branch. If expression behavior differs, send actual error; do not assume.
Docs: https://docs.n8n.io/integrations/builtin/core-nodes/n8n-nodes-base.if/ and https://docs.n8n.io/integrations/builtin/core-nodes/n8n-nodes-base.stopanderror/

## Follow-up report
Learner confirms intentional Stop And Error produced failure and restored workflow succeeded. IF setup previously confirmed. No raw recovery JSON or execution IDs supplied; original null observation remains unchanged. Proceed to M01.06 to review real export and final outputs.

## Gate
M01.05 behavioral recovery reported complete; full acceptance evidence pending during M01.06. No external calls or AI. M01.01 understanding and M01.04 direct earlier output remain pending; M01.03 one empty item explicitly observed by learner and accepted as learner observation. No production claims.

## Full export confirmation
Learner-provided JSON confirms both Set nodes typeVersion 3.5, restored mapping with title.trim() and label separator space, IF strict boolean true, false connected to Stop and Error. This establishes static configuration, not the exact evaluator branch in the earlier run. Runtime recovery remains learner-reported; see M01-06.md for import experiment.

## Closure on learner evidence
M01.06 imported copy produced [{"title":"Build first business workflow","status":"pending","source":"manual","label":"[pending] Build first business workflow"}]. Restored logic and IF True reported; deliberate failure and recovery previously reported. Accept M01.05 for basic learning, not independent reproduction of original cases. No separate execution IDs available.
