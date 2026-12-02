# TODO — Current work

**Current phase: M01.06 — Workflow JSON & Git; final lab evidence pending.** Chỉ mở một bài thực hành tại một thời điểm.

## M00 — foundation
- [x] M00.01 Xác định mục tiêu nghiên cứu và phạm vi (README, REQ-001).
- [x] M00.02 Chuẩn bị AGENTS.md, .agent và các skill.
- [x] M00.03 Chuẩn bị roadmap, kiến trúc khái niệm, checklist và quy tắc an toàn.
- [x] M00.04 Soạn LAB-001 và mẫu ghi bằng chứng.
- [x] M00.05 Kiểm tra commit và nhánh main/dev; người học xác nhận baseline.

## M01 — automation fundamentals (đang thực hiện)
- [ ] M01.01 Giải thích workflow, node, trigger, execution; chọn cách truy cập n8n. Đã chọn local Docker theo báo cáo người học; kiểm tra hiểu khái niệm ở cuối LAB-001.
- [x] M01.02 Local n8n 2.49.9, HTTP 200 /healthz theo output người học cung cấp; xem docs/labs/M01-01.md.
- [x] M01.03 Manual Trigger: người học xác nhận quan sát 1 item rỗng (không có JSON gốc).
- [ ] M01.04 Thêm Edit Fields, kiểm tra input/output (người học báo hoàn thành; actual JSON chưa gửi).
- [ ] M01.05 Chạy lại với input khác và xem execution; 10/10 thao tác reported, actual Success/null title không đủ xác nhận recovery. M01.05a: người học xác nhận Stop And Error thất bại và recovery thành công; actual recovery JSON/IDs còn thiếu, đối chiếu trong M01.06. Xem docs/labs/M01-05-RESULT.md.
- [ ] M01.06 Đã export local và đối chiếu graph 5 node/4 kết nối từ output người học; còn review toàn bộ parameters/metadata/secrets, commit JSON portable trên dev, import bản sao và đối chiếu output. Xem docs/labs/M01-06.md.
- [ ] M01.07 Chốt dây chuyền nghiệp vụ đầu tiên với người học.

## Backlog
M02–M11 xem ROADMAP.md. Tách task chi tiết khi phase được mở, không đánh dấu trước.
