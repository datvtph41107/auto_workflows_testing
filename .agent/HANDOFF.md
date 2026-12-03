# Handoff — RESET-001
Date: 2026-12-03.
Active requirement: REQ-004; session: S-RESET-001.
- Chủ dự án yêu cầu reset workflow local và xây lại baseline, setup/access, session isolation, core/subtask inheritance.
- Repo pre-reset 378aaa6a60727e9c05ff5222bd8d6d4b507afaac; các workflow definition cũ giữ trong Git history, không triển khai lại.
- Baseline v1 đã soạn; local cleanup, n8n health, workflow inventory empty chưa xác minh. Thực hiện docs/onboarding/RESET-001.md. Không xóa volume, tài khoản, credentials; giữ Issue #1.
- Next after cleanup: SETUP-001, /init on fresh chat and access verification, then first connectivity workflow from new contract.
- OpenAI API path superseded and deferred; no mandatory paid API, no dispatcher/agent/Figma execution yet. Main unchanged.
