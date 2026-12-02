# Working method

## Một vòng làm việc
Problem → Research → Requirement → Options → Decision → Implementation → Verification → Documentation.

Đặt câu hỏi, nêu baseline thực tế. Mô tả surface/root/mechanism/impact/solution/operation. Chọn phương án tối thiểu đủ đáp ứng; ghi chi phí học, phí dịch vụ, vận hành và rollback. Không đồng nhất ví dụ với kết quả thực thi.

## Workspace-first (ADR-002)
GUI-native, code-assisted, Git-versioned. n8n is authoritative for current draft/published/runtime state; Git is authoritative for reviewed portable snapshots and requirement history. No automatic sync. Use the existing workflow, export at meaningful change checkpoints, reconcile conflicts before editing, and apply code patches only when beneficial. See [workflow change control](operations/WORKFLOW-CHANGE-CONTROL.md).

## Source of truth
- Requirement: docs/requirements/
- Giai đoạn: ROADMAP.md; trạng thái task: TODO.md
- Quyết định: docs/decisions/
- Bằng chứng lab: docs/labs/ (redacted)
- Workflow definition snapshots: workflows/ (reviewed, not live runtime).
- Handoff: .agent/HANDOFF.md
- Agent behavior: AGENTS.md và skills

## Git
Init main chứa baseline. Dev dành cho thực hành; commit nhỏ dạng docs:, lab:, feat:, fix:. Kiểm tra git status/diff, không force; main chỉ nhận thay đổi đã duyệt sau init. Nếu có thay đổi ngoài phạm vi, dừng ghi đè và báo.

## Definition of done
Requirement rõ; version và bước tái hiện; expected và actual được tách; log/ID hoặc bằng chứng đã che bí mật; một failure case nếu phù hợp; ghi giới hạn, rollback và cập nhật TODO/handoff. Với docs-only, kiểm tra cấu trúc, liên kết và nội dung; không tuyên bố test runtime.
