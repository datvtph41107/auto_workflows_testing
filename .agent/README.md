# Project agent workspace

.agent/ là thư mục quy ước riêng của project, không phải manifest chuẩn được mọi AI client tự động đọc.
- HANDOFF.md: checkpoint hiện tại và cách tiếp tục.
- SESSION-TEMPLATE.md: mẫu báo cáo một lượt làm việc.

AGENTS.md ở root là chỉ dẫn chung. Skills thực tế được đặt trong .agents/skills/ theo dạng SKILL.md có YAML frontmatter name và description. Client không hỗ trợ discovery cần đọc thủ công. Các file này không tạo agent runtime, không cấp quyền hoặc tự chạy tác vụ.
