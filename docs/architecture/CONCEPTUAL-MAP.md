# Conceptual architecture — hypothesis, not deployment

```mermaid
flowchart TD
 H[Human goal] --> A[AI assistant optional]
 H --> W[Workflow engine optional]
 A --> T[API or MCP tools]
 A --> W
 W --> R[Rule-based processing]
 W --> L[LLM or agent optional]
 L --> T
 T --> S[Applications]
 R --> S
 W --> S
 S --> D[Business data]
 D --> S
 W --> V[Execution records]
 H --> P[Approval policy]
 P --> W
```

Human định nghĩa mục tiêu và duyệt. n8n là workflow runtime/điều phối, không bắt buộc cho mọi việc. LLM suy luận; agent kết hợp model, tool và vòng lặp có giới hạn. MCP là giao thức host/client/server để truy cập tools/resources, không phải scheduler. Plugin/connector đóng gói tích hợp; API thực hiện chức năng, webhook báo sự kiện. PostgreSQL/Supabase là lựa chọn dữ liệu; mỗi ứng dụng có owner dữ liệu riêng.

## First baseline
Manual trigger → Edit Fields → observable JSON. Không AI, MCP, external API, database nghiệp vụ. Sau đó chọn từng dependency qua requirement. GitHub lưu tài liệu và export đã làm sạch, không lưu credential/runtime state.

## Open questions
Cần cloud hay local? Agent nào có runtime phù hợp? Chi phí/permission/API của mỗi integration? Cần xác minh theo phiên bản và use case.
