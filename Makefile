.PHONY: dev test lint-api

dev:
	docker compose up -d --build --wait

# shortcut: só o backend tem testes; adicionar web/desktop/mobile quando existirem
test:
	cd backend && go test ./...

lint-api:
	npx --yes @redocly/cli@2.93.0 lint docs/openapi.yaml
