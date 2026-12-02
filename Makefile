.PHONY: health workflows restart import-new

health:
	curl -fsS http://localhost:5679/healthz
	@echo

workflows:
	docker compose exec -T n8n n8n list:workflow

restart:
	docker compose restart n8n

import-new:
	@test -n "$(FILE)" || { echo "Usage: make import-new FILE=workflows/file.json"; exit 1; }
	python3 scripts/import-workflow.py "$(FILE)"
