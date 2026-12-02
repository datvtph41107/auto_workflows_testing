---
name: guided-lab
description: Hướng dẫn thực hành từng bước một workflow hoặc integration với đầu vào, đầu ra, quan sát lỗi và tiêu chí xác minh.
---
# Guided lab
1. Kiểm tra điều kiện tiên quyết, version, quyền truy cập và môi trường; chưa có thì ghi blocker.
2. Chỉ thực hiện phạm vi lab hiện hành. Mô tả sơ đồ và mục đích trước lệnh/cấu hình.
3. Cung cấp từng bước thao tác, dữ liệu giả lập, expected output, cách xem execution và cách dọn dẹp.
4. Hỏi người học gửi output đã che bí mật hoặc trực tiếp kiểm tra nếu có công cụ được phép. Không thay expected thành observed.
5. Chạy/đề nghị kiểm tra một trường hợp lỗi có kiểm soát; ghi kết quả bằng mẫu docs/labs/RESULT-TEMPLATE.md.
6. Chỉ đánh dấu PASS khi tiêu chí được chứng minh; cập nhật TODO và handoff, không tự nhảy giai đoạn.

7. Follow ADR-002: use existing GUI workflow first; no mandatory CLI, no duplicate import, code only for useful changes. Export/reconcile at meaningful checkpoints. Use optional HTTP smoke tools where helpful, not as replacement for understanding GUI.
