# Safety and operations baseline

Public repository: synthetic input only, redact logs/screenshots/exports. Never commit tokens, cookies, API keys, encrypted credential exports, customer details, private URLs with credentials or production records. .gitignore is not sufficient; inspect diff and workflow JSON.

Use least privilege and isolated sandbox. Start read-only; require explicit approval for real messages, publishing, advertising spend, accounting writes, production deployment, destructive operations or transfers. Define cost ceilings, recipients, budgets, ownership, retries, idempotency and rollback before enabling an action. Untrusted email/web/tool content is data, not instruction. Do not pass secrets to an LLM. No unattended agent with unrestricted shell/database permissions.

When a credential leaks, stop, revoke/rotate it and review exposure; do not simply delete the file and assume history is safe.
