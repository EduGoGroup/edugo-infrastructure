MODULE_NAME = github.com/EduGoGroup/edugo-infrastructure/postgres
MODULE_PATH = postgres
ROOT_DIR = ..
BUILD_DIR = build
BUILD_COMMAND = mkdir -p $(BUILD_DIR) && go build -o $(BUILD_DIR)/runner ./cmd/runner && go build -o $(BUILD_DIR)/seed ./cmd/seed

include ../make/go-module.mk

.PHONY: test-integration runner-up seed seed-production seed-development seed-all

# Gate local obligatorio (plan 054, S.6): la CI no lo corre. Pide Docker. GOWORK=off para medir
# contra los tags reales. Un solo Postgres para toda la corrida (../scripts/with-test-postgres.sh) y una
# base vacía por prueba en él (internal/pgtest): antes cada prueba levantaba su contenedor, unos 30 por
# corrida, y Docker Desktop a veces no publicaba el puerto de alguno («port 5432/tcp not found»).
TEST_INTEGRATION_FLAGS ?= -tags integration -count=1 -timeout 30m -v

test-integration: ## Ejecutar tests de integración (requiere Docker, o un Postgres en EDUGO_TEST_PG_ADDR; gate local, no de CI)
	@[ -n "$$EDUGO_TEST_PG_ADDR" ] || command -v docker >/dev/null 2>&1 || { echo "$(RED)Docker no está instalado$(NC)"; exit 1; }
	@[ -n "$$EDUGO_TEST_PG_ADDR" ] || docker info >/dev/null 2>&1 || { echo "$(RED)Docker no está corriendo$(NC)"; exit 1; }
	@echo "$(BLUE)Ejecutando tests de integración...$(NC)"
	@ENABLE_INTEGRATION_TESTS=true GOWORK=off ../scripts/with-test-postgres.sh $(GO) test $(TEST_INTEGRATION_FLAGS) ./...
	@echo "$(GREEN)Tests de integración completados$(NC)"

runner-up: ## Aplicar estructura + seeds de producción + seeds de desarrollo
	@go run ./cmd/runner all

seed-production: ## Aplicar solo seeds de producción
	@go run ./cmd/seed production

seed-development: ## Aplicar solo seeds de desarrollo
	@go run ./cmd/seed development

seed-all: ## Aplicar seeds de producción + desarrollo
	@go run ./cmd/seed all

seed: seed-all ## Alias de seeds completos
	@true
