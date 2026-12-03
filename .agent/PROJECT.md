# Project identity — v1
project_id: auto_workflows_testing
repository: https://github.com/datvtph41107/auto_workflows_testing
development_branch: dev
baseline_version: 1.0
current_requirement: REQ-004
## Business target
Một hệ thống phát triển dự án từ thảo luận, requirement và task được phê duyệt đến n8n điều phối GitHub, coding runtime, Figma, docs/Obsidian, data và reporting. ChatGPT thực hiện reasoning trong chat; không mặc định gọi AI API có phí. AI độc lập cần runtime được kiểm chứng riêng.
## Ownership
- Project owner: duyệt nghiệp vụ, core change và phạm vi thực thi.
- Core: GitHub versioned requirements, decisions, commands và architecture.
- Session: bản ghi riêng theo ID, requirement revision và evidence; TODO/HANDOFF là index, không thay lịch sử.
- n8n: draft/published workflow, credential, runtime và executions.
- Service owner: GitHub source/PR/Issue, Figma design, Markdown tri thức; Supabase chỉ khi có nhu cầu state đã xác lập.
- Account/plugin/environment binding không phải project identity; IDs và secret lưu ở môi trường riêng, không hardcode vào portable workflow.
## Evidence
Pre-reset history 378aaa6a60727e9c05ff5222bd8d6d4b507afaac; WF-00 manual roundtrip #53, WF-01 manual context và parent call theo bằng chứng người dùng. Không có OpenAI API execution hay automatic dispatcher được xác minh. New baseline phải test lại sau reset.
