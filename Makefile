.PHONY: dev test lint-api web-dev web-test desktop-dev desktop-build

dev:
	docker compose up -d --build --wait

# shortcut: backend e web; adicionar mobile quando existir (desktop só tem build, sem testes próprios)
test: web-test
	cd backend && go test ./...

web-dev:
	cd web && npm run dev

web-test:
	cd web && { test -d node_modules || npm ci --silent; } && npm test

lint-api:
	npx --yes @redocly/cli@2.93.0 lint docs/openapi.yaml

# API_URL: backend HTTPS que o app usa (ex.: https://api.exemplo.com); entra no bundle (não é segredo).
desktop-dev:
	cd desktop && { test -d node_modules || npm ci --silent; } && VITE_API_URL=$(API_URL) npm run dev

desktop-build:
	@test -n "$(API_URL)" || { echo "uso: make desktop-build API_URL=https://api.exemplo.com"; exit 1; }
	cd web && { test -d node_modules || npm ci --silent; }
	cd desktop && { test -d node_modules || npm ci --silent; } && VITE_API_URL=$(API_URL) npm run build
