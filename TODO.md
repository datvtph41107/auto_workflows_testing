# TODO — Current work

**Current phase: M03.01 — Engineering Intake local HTTP contract.** Chỉ mở một bài thực hành tại một thời điểm.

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
- [ ] M03.01b Import, deliberately publish local only, verify curl and 8/8 smoke cases; see docs/labs/M03-01.md.
- [ ] M03.02 Evaluate GitHub issue integration after intake gate; no external writes yet.

## Backlog
M04–M11 xem ROADMAP.md. Tách task chi tiết khi phase được mở, không đánh dấu trước.
