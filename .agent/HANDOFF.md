# Handoff — M01.01

Ngày: 2026-12-02

## Baseline
- Người học báo đã clone thành công và yêu cầu tiếp tục; main/dev đã được xác minh ở checkpoint init a896eb6. Không quan sát được Git status local.
- M00 đóng; M01.01 đang thực hiện. Tài liệu khái niệm và Compose local tùy chọn đã chuẩn bị.
- Chưa chạy Docker, chưa quan sát runtime/health check, chưa có execution ID, chưa kết nối credential, AI hay MCP.

## Next — duy nhất M01.01
1. Đọc docs/labs/M01-01.md; chọn cloud, local hoặc instance sẵn có. Đề xuất local Docker do môi trường WSL trước đây.
2. Nếu chọn local, chạy preflight; nếu không có xung đột thì dùng Compose tùy chọn ở root. Gửi output đã lọc của Docker version, compose ps, n8n --version và health check.
3. Sau bằng chứng đó, ghi lựa chọn và xác nhận M01.01/M01.02 theo tiêu chí thực tế; tiếp tục Manual Trigger của LAB-001. Không đánh dấu PASS trước.

## Open decisions
- Môi trường local đề xuất, chưa xác nhận đã chạy.
- Dây chuyền nghiệp vụ, AI provider, database, MCP, plugin, production chưa chọn.
