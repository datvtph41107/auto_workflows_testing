# Roadmap

Mỗi giai đoạn là một khả năng có thể kiểm chứng, không phải danh sách công nghệ bắt buộc. TODO.md là nguồn tiến độ hiện tại.

| ID | Giai đoạn | Kết quả để qua cổng |
|---|---|---|
| M00 | Foundation | Tài liệu, quy chuẩn, backlog, checkpoint repo |
| M01 | Automation fundamentals | Manual Trigger → Edit Fields, giải thích input/output và execution; LAB-001 |
| M02 | n8n runtime | So sánh cloud/local, version, lưu workflow, restart, lỗi, export/import |
| M03 | Integration | Webhook, API, credentials, notification sandbox; kiểm chứng request/response |
| M04 | Data | Đọc/ghi dữ liệu giả lập có kiểm soát, schema, idempotency; so sánh PostgreSQL/Supabase |
| M05 | AI integration | LLM API, structured output, validation, phí và fallback |
| M06 | Agent | Tool calling, giới hạn vòng lặp, quyền hạn; so sánh workflow cố định |
| M07 | MCP | Host/client/server, tool discovery, gọi tool read-only; so sánh API |
| M08 | Software delivery | Requirement → design → code → review; Figma/GitHub/coding runtime theo quyền |
| M09 | Business operations | Chọn từng use case: marketing, ads, CRM, finance, data entry, reporting |
| M10 | Cross-functional | Chuyển giao trạng thái giữa hai dây chuyền, ownership và lỗi |
| M11 | Production readiness | Threat model, retry, audit, backup, recovery, chi phí, approval |

M01 hoàn thành; người học chọn A Engineering và JSON-first. M02 PASS theo learner evidence; M03.01 local intake definition triển khai, runtime pending; M04–M11 chưa mở. Có thể đổi thứ tự bằng decision khi phát hiện dependency. Không coi hoàn thành giai đoạn là đã production-ready.

Working method updated by ADR-002: GUI-native, code-assisted, Git-versioned. Prior JSON/CLI experiments remain valid capabilities, not mandatory process.

## Revised target (REQ-003)
User prioritizes live ChatGPT → n8n → GitHub → feedback, then project knowledge, agent coding, Figma, Obsidian, state/reporting. WF-00 first; M03.01 and community tool pilot deferred, not passed. No new service until its connection and need are established.
