.PHONY: dev test

dev:
	docker compose up -d --build --wait

# shortcut: só o backend tem testes; adicionar web/desktop/mobile quando existirem
test:
	cd backend && go test ./...
