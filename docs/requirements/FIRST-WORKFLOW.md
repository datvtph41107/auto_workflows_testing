# First workflow — lựa chọn

Đã duyệt A Engineering (2026-12-02). Bài kỹ thuật tối thiểu LAB-001 không phụ thuộc lựa chọn nghiệp vụ.

| Option | Flow | Học được | Rủi ro/độ khó |
|---|---|---|---|
| A Engineering | Requirement → task → design/code handoff | GitHub, Figma, agent | cao |
| B Marketing | Brief → draft → review | LLM, content | vừa |
| C Reporting | Sample data → aggregate → report | JSON, SQL, notification | thấp |
| D Work intake | Form/webhook → validate → task → notification | Trigger, mapping, storage, integration | thấp |
| E Finance | Sample invoice → extract → review | dữ liệu cấu trúc, approval | vừa/cao |
| F Ads | Sample metrics → analysis → recommendation | API, KPI | cao |

Đề xuất D sau LAB-001: input request_id/title/department, output task có status pending và thông báo sandbox. Không ghi dữ liệu thật. Thành công khi chạy hai input khác nhau, quan sát execution, kiểm tra thiếu title và xử lý duplicate trước khi dùng bên ngoài. So sánh cách làm thủ công, workflow n8n, script riêng. Người học chọn sau khi hiểu runtime.

## M01.07 proposal after LAB-001
A Engineering as long-term destination, D Work intake as first slice; this reconciles earlier D suggestion with engineering goal without assuming Figma/AI are prerequisites. See [REQ-002](REQ-002.md). Learner selected A and JSON-first on 2026-12-02; first slice is work intake per REQ-002. M02 runtime gate before M03.

Working method superseded 2026-12-02 by ADR-002: A Engineering remains chosen; GUI-native, code-assisted and Git-versioned replace mandatory JSON-first.
