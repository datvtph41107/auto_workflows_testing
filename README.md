# AI Engineering Workspace
Baseline v1 — reset 2026-12-03. Repository: datvtph41107/auto_workflows_testing, development branch dev.
## Bắt đầu
1. Mở [BOOTSTRAP.md](.agent/BOOTSTRAP.md) để khởi tạo AI Client/chat mới. Đọc [AGENTS.md](AGENTS.md), [PROJECT.md](.agent/PROJECT.md), [COMMANDS.md](.agent/COMMANDS.md).
2. Xem [REQ-004](docs/requirements/REQ-004.md), [TODO](TODO.md), [HANDOFF](.agent/HANDOFF.md), [ROADMAP](ROADMAP.md).
3. Thực hành [RESET-001](docs/onboarding/RESET-001.md), sau đó [setup/access](docs/onboarding/SETUP.md). GUI-native, code-assisted, Git-versioned; không cần OpenAI API key.
4. Dùng [session protocol](docs/operations/SESSION-PROTOCOL.md) cho mỗi phiên và [permission matrix](docs/operations/ACCESS.md) cho từng môi trường.
## Trạng thái
RESET-001: baseline source được chuẩn bị; dọn workflow local và xác minh runtime chưa hoàn thành. Không import workflow cũ. Không bật dispatcher.
## Lịch sử
Mốc trước reset: https://github.com/datvtph41107/auto_workflows_testing/tree/378aaa6a60727e9c05ff5222bd8d6d4b507afaac. Các M00–M03/WF-00–WF-02 là nghiên cứu lịch sử, không phải baseline triển khai hiện hành. Lịch sử commit, docs cũ và Issue #1 giữ nguyên. Xem [ADR-003](docs/decisions/ADR-003.md).
Repo public: chỉ synthetic/sanitized data; không ghi credential, nội dung hội thoại riêng tư hoặc dữ liệu nội bộ.
