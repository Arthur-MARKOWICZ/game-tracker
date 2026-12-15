.PHONY: dev test lint-api web-dev web-test

dev:
	docker compose up -d --build --wait

# shortcut: backend e web; adicionar desktop/mobile quando existirem
test: web-test
	cd backend && go test ./...

web-dev:
	cd web && npm run dev

web-test:
	cd web && { test -d node_modules || npm ci --silent; } && npm test

lint-api:
	npx --yes @redocly/cli@2.93.0 lint docs/openapi.yaml
