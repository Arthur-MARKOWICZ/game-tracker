.PHONY: dev test

dev:
	docker compose up -d --wait

# shortcut: placeholder, cada módulo passa a rodar seus testes quando existirem
test:
	@echo "sem testes ainda"
