.PHONY: health readiness workflows restart import-new wait-ready execute doctor context verify-baseline

BROKER_PORT ?= 5680

health:
	python3 scripts/runtime.py health

readiness:
	python3 scripts/runtime.py readiness

workflows:
	python3 scripts/runtime.py readiness
	docker compose exec -T n8n n8n list:workflow

restart:
	docker compose restart n8n

import-new:
	@test -n "$(FILE)" || { echo "Usage: make import-new FILE=workflows/file.json"; exit 1; }
	python3 scripts/import-workflow.py "$(FILE)"

wait-ready:
	python3 scripts/runtime.py wait-ready

execute:
	@test -n "$(ID)" || { echo "Usage: make execute ID=workflow-id"; exit 1; }
	python3 scripts/runtime.py readiness
	docker compose exec -T -e N8N_RUNNERS_BROKER_PORT=$(BROKER_PORT) n8n n8n execute --id="$(ID)"

doctor:
	python3 scripts/doctor.py

context:
	@mkdir -p exports-private
	python3 scripts/build-context.py > exports-private/project-context.md
	@echo "Review exports-private/project-context.md before sharing (pinned local HEAD)"

verify-baseline:
	python3 scripts/verify-baseline.py
