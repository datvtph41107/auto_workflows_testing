# Bootstrap — mở chat mới
Sao chép phần prompt sau vào bất kỳ AI Client có GitHub access, hoặc cung cấp context bundle tạo bằng make context nếu không có connector.
```
/init
Repository: https://github.com/datvtph41107/auto_workflows_testing/tree/dev
Branch: dev
Đọc .agent/BOOTSTRAP.md, AGENTS.md, .agent/PROJECT.md, .agent/COMMANDS.md, TODO.md, .agent/HANDOFF.md, docs/requirements/REQ-004.md, docs/operations/SESSION-PROTOCOL.md và docs/operations/ACCESS.md tại cùng commit SHA. Xác định giai đoạn hiện tại, requirement, bằng chứng, công cụ thực sự truy cập được và các quyền chưa xác minh. Hướng dẫn setup theo docs/onboarding/SETUP.md nếu thiếu. Không giả định lịch sử chat hoặc credentials từ tài khoản khác. Chỉ đọc, không ghi GitHub, publish hay dispatch trong /init. Báo READY / SETUP_REQUIRED / BLOCKED kèm evidence và bước tiếp theo.
```
Nếu client không đọc được repo: clone dev, chạy make context, upload exports-private/project-context.md sau khi review. Snapshot offline phải ghi revision và có thể cũ; không dùng để dispatch nếu không đối chiếu live. /init không tự mở hoặc tự cấp quyền plugin.
