# auto_workflows_testing

Phòng thực hành xây dựng hệ thống tự động hóa công việc và vận hành doanh nghiệp có sự phối hợp của con người, phần mềm, dữ liệu và AI.

**Trạng thái:** WF-02 — AI Requirement Review. WF-00 manual PASS (#53); WF-01 manual context PASS (9 docs, 18299 bytes); WF-02 definition prepared, local runtime pending. [REQ-003](docs/requirements/REQ-003.md) · [WF-00](docs/labs/WF-00.md).

**Phương pháp:** GUI-native, code-assisted, Git-versioned ([ADR-002](docs/decisions/ADR-002.md), [quy trình thay đổi](docs/operations/WORKFLOW-CHANGE-CONTROL.md)). n8n là workspace chính; JSON/CLI hỗ trợ khi cần, không bắt buộc.

## Bắt đầu
1. Đọc [AGENTS.md](AGENTS.md) nếu là AI hỗ trợ.
2. Đọc [requirement nền tảng](docs/requirements/REQ-001.md) và [roadmap](ROADMAP.md).
3. Xem [TODO.md](TODO.md) để biết duy nhất công việc đang mở.
4. Đọc [handoff](.agent/HANDOFF.md) và [phương pháp làm việc](docs/WORKING-METHOD.md).
5. Đọc [M01.01 — môi trường và khái niệm](docs/labs/M01-01.md).
6. Thực hành theo [LAB-001](docs/labs/LAB-001.md), [M01.06 — Workflow JSON & Git](docs/labs/M01-06.md) đã thực hành; [REQ-002 — Engineering intake](docs/requirements/REQ-002.md) đã duyệt; [M02](docs/labs/M02.md) hoàn thành; [M03.01](docs/labs/M03-01.md) tạm hoãn; [WF-00](docs/labs/WF-00.md) manual PASS; [WF-01](docs/labs/WF-01.md) manual PASS; hiện tại [WF-02](docs/labs/WF-02.md).

## Đích đến
Khả năng tự thiết kế, thực hiện, kiểm chứng và vận hành dây chuyền từ yêu cầu tới kết quả: phát triển web, thiết kế, marketing, quảng cáo, CRM, nhập liệu, thu chi và báo cáo. Không mặc định n8n, Supabase, MCP hoặc multi-agent là bắt buộc.

## Tài liệu
- [Bản đồ kiến trúc khái niệm](docs/architecture/CONCEPTUAL-MAP.md)
- [Các lựa chọn dây chuyền đầu tiên](docs/requirements/FIRST-WORKFLOW.md)
- [Nguồn nghiên cứu](docs/research/SOURCES.md)
- [Quy trình an toàn](docs/operations/SAFETY.md)
- [Nhật ký quyết định](docs/decisions/ADR-001.md)

Repository công khai: chỉ lưu dữ liệu giả lập đã làm sạch. Không commit bí mật, dữ liệu khách hàng hoặc export chứa credential. Không có giấy phép được chọn ở thời điểm init.
