# TODO — Current work

**Current phase: WF-02 — AI Requirement Review (REQ-003). M03.01 remaining work deferred by user direction.** Chỉ mở một bài thực hành tại một thời điểm.

## M00 — foundation
- [x] M00.01 Xác định mục tiêu nghiên cứu và phạm vi (README, REQ-001).
- [x] M00.02 Chuẩn bị AGENTS.md, .agent và các skill.
- [x] M00.03 Chuẩn bị roadmap, kiến trúc khái niệm, checklist và quy tắc an toàn.
- [x] M00.04 Soạn LAB-001 và mẫu ghi bằng chứng.
- [x] M00.05 Kiểm tra commit và nhánh main/dev; người học xác nhận baseline.

## M01 — automation fundamentals (hoàn thành)
- [x] M01.01 Local Docker; hiểu qua thực hành trigger, node, execution, JSON definition và runtime; người học nhận ra code-assisted development.
- [x] M01.02 Local n8n 2.49.9, HTTP 200 /healthz theo output người học cung cấp; xem docs/labs/M01-01.md.
- [x] M01.03 Manual Trigger: người học xác nhận quan sát 1 item rỗng (không có JSON gốc).
- [x] M01.04 Edit Fields: cấu hình thật và output import khớp cả bốn trường; thao tác ban đầu theo báo cáo người học.
- [x] M01.05 Data flow, validation, failure/recovery: deliberate stop và recovery theo báo cáo; actual output bản import hợp lệ xác nhận logic restored; lưu giới hạn evidence ở docs/labs/M01-05-RESULT.md.
- [x] M01.06 Portable JSON versioned, Python edit/import thành công theo báo cáo 7/7, output thực tế khớp expected và original intact theo xác nhận. Xem docs/labs/M01-06.md.
- [x] M01.07 Người học chọn A Engineering và JSON-first; REQ-002 approved, Work intake là lát cắt đầu tiên.

## M02 — runtime
- [x] M02.01 Chốt local runtime, volume và phương pháp JSON-first; chuẩn bị Makefile/script, kiểm tra source CLI đúng tag.
- [x] M02.02 Kiểm tra health, workflow IDs trước/sau restart và database file.
- [x] M02.03 Import bản mới bằng Server CLI, xác minh ID mới/original intact.
- [x] M02.04 Execute bản mới và ghi output, chốt gate trước M03.

## M03 — integration
- [x] M03.01a Build JSON workflow, synthetic fixtures and smoke test; inspect exact node versions.
- [x] M03.01-W1 Điều chỉnh phương pháp theo yêu cầu người học; ADR-002 + DEV-01, update agent/guide.
- [x] M03.01-W2 Optional read-only review-workflow.py; 5/5 synthetic checks in assistant sandbox, live export pending.
- [ ] M03.01-T1 Trial n8n-as-code extension on one existing unpublished workflow; read-only API/list/pull, check fidelity; docs/research/N8N-COMMUNITY-TOOLS.md. No migration until verified.
- [ ] M03.01b Mở workflow hiện có hoặc import một lần qua GUI; test input/output và hai nhánh, kiểm tra 8 HTTP cases (manual hoặc smoke script); publish local khi cần. Xem docs/labs/M03-01.md.
- [ ] M03.01-W3 Khi có thay đổi có chủ đích, review GUI export và reconcile với Git; không yêu cầu sửa giả để đủ checklist.
- [ ] M03.02 Evaluate GitHub issue integration after intake gate; no external writes yet.

## Backlog
M04–M11 xem ROADMAP.md. Tách task chi tiết khi phase được mở, không đánh dấu trước.

## WF-00 — first real service chain
- [x] WF-00.01 Verify ChatGPT GitHub connection and dev ref; record REQ-003.
- [x] WF-00.02 Create actual single-use issue #1 and author n8n workflow definition, source schema inspected.
- [x] WF-00.03 Configure GitHub credential in n8n, import once via GUI and deliberately run probe (manual or schedule).
- [x] WF-00.04 Verify manual execution #53 and issue #1 closed; blob SHA matched. Keep unpublished. Closed guard re-run / schedule not tested; deferred to dispatcher.

## WF-01 — Project Context
- [x] WF-01.01 Author pinned-revision context workflow with nine documents; inspect upstream node/runner source.
- [x] WF-01.02 Import once, reuse GitHub credential in two nodes, execute and verify one decoded context package.
- [ ] WF-01.03 Add trigger on existing local WF-01; verify parent call (definition updated).
- [ ] Figma file-level access and n8n Figma service integration (ChatGPT account connection verified only).

## WF-02 — AI Requirement Review
- [x] WF-02.01 Build structured review definition and quote checks, no automatic approval.
- [ ] WF-02.02 Bind local WF-01 ID and verify sub-workflow call.
- [ ] WF-02.03 Configure OpenAI credential and run one review; verify output and usage.
- [ ] WF-02.04 Review findings/task plan manually; then design controlled dispatcher.
