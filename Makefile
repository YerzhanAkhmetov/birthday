.DEFAULT_GOAL := build

BINARY_NAME = svc
BUILD_PATH = cmd/build
SERVICE_NAME = birthday_v1

# vendor repo sparse dirs
protos-dirs = google protoc-gen-openapiv2 common
vendor-proto-dirs = vp-common

.SILENT:

build:
	mkdir -p $(BUILD_PATH)
	CGO_ENABLED=0 go build -o $(BUILD_PATH)/$(BINARY_NAME) cmd/main.go

clean:
	rm -rf $(BUILD_PATH)

lint:
	golangci-lint run

# Установка плагинов protoc
proto-plugins:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest

# Устанавливаем vendor-proto файлы
refresh-vendor-proto:
	rm -rf vendor-proto && \
		git clone --depth=1 --filter=blob:none --sparse git@github.com:mechta-market/protos.git vendor-proto
	cd vendor-proto && git sparse-checkout set $(protos-dirs)
	cd vendor-proto && rm -rf .git .idea && find . -type f ! -name '*.proto' -delete

vp-%:
	mkdir -p pkg/proto
	protoc -I vendor-proto \
	--go_out pkg/proto --go_opt paths=source_relative \
	--go_opt=Mcommon/common.proto=`go list -m `/pkg/proto/common \
	--go-grpc_out pkg/proto --go-grpc_opt paths=source_relative \
	--grpc-gateway_out pkg/proto --grpc-gateway_opt paths=source_relative \
	vendor-proto/$(subst vp-,,$@)/*.proto

generate-vendor-proto-dirs: $(vendor-proto-dirs)

generate-proto-$(SERVICE_NAME):
	mkdir -p pkg/proto
	protoc -I vendor-proto -I api/proto \
	--go_out pkg/proto --go_opt paths=source_relative \
	--go_opt=Mcommon/common.proto=`go list -m `/pkg/proto/common \
	--go-grpc_out pkg/proto --go-grpc_opt paths=source_relative \
	--grpc-gateway_out pkg/proto --grpc-gateway_opt paths=source_relative \
	--openapiv2_out=json_names_for_fields=false,allow_merge=true,merge_file_name=api:docs \
	api/proto/$(SERVICE_NAME)/*.proto

generate-proto: generate-vendor-proto-dirs generate-proto-$(SERVICE_NAME)

# ---------- Локальный запуск (docker-compose.yml: проект «birthday», порты 284xx) ----------
COMPOSE = docker compose

.PHONY: up down destroy logs ps db-up db-psql run check smoke web web-build

# собрать образ и запустить всё (БД + приложение), дождаться, пока станут healthy
up:
	test -f .env || { echo "Нет .env: cp .env.example .env и заполни"; exit 1; }
	$(COMPOSE) up -d --build --wait
	echo "Сайт: http://127.0.0.1:28480   API: http://127.0.0.1:28480/api   служебный: http://127.0.0.1:28403/healthcheck   БД: 127.0.0.1:28432"

# остановить всё (данные БД остаются в томе birthday_pgdata)
down:
	$(COMPOSE) down

# удалить ВСЁ этого проекта: контейнеры, сеть, том с данными БД (birthday_pgdata) и образ birthday:local.
# Чужие проекты и общий образ postgres не трогает. Спросит подтверждение (без вопроса: make destroy CONFIRM=yes)
destroy:
	if [ "$(CONFIRM)" != "yes" ]; then \
		printf "Удалить контейнеры, сеть, ДАННЫЕ БД и образ проекта birthday? Набери yes: "; read ans; \
		[ "$$ans" = "yes" ] || { echo "Отменено"; exit 1; }; \
	fi
	JWT_SECRET=$${JWT_SECRET:-unused} $(COMPOSE) down --volumes --remove-orphans
	docker image rm birthday:local 2>/dev/null || true
	echo "Проект birthday удалён из Docker"

logs:
	$(COMPOSE) logs -f --tail=100

ps:
	$(COMPOSE) ps

# только БД — для `make run` (PG_DSN в .env → 127.0.0.1:28432)
db-up:
	$(COMPOSE) up -d --wait postgres
	echo "БД готова: 127.0.0.1:28432"

# консоль SQL
db-psql:
	$(COMPOSE) exec postgres psql -U birthday -d birthday

# приложение без Docker (быстрее при разработке); остановка — Ctrl+C.
# Сайт на том же порту — если собран (make web-build → web/dist), иначе только API
run:
	test -f .env || { echo "Нет .env: cp .env.example .env и заполни"; exit 1; }
	go run ./cmd/

# то же, что job «go» в CI: формат, vet, сборка, тесты, уязвимости
check:
	test -z "$$(gofmt -l cmd internal)" || { echo "Не отформатированы:"; gofmt -l cmd internal; exit 1; }
	go vet ./...
	go build ./...
	go test -race ./...
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...
	echo "check: всё ок"

# дымовая проверка приложения из `make up` (как в CI). Работает, пока админ не сменил пароль из .env
smoke:
	set -a && . ./.env && set +a && BASE=http://127.0.0.1:28480 SYS=http://127.0.0.1:28403 bash .github/scripts/smoke.sh

# фронт в режиме разработки: http://127.0.0.1:28473 (API — в бэкенд из `make up` на 28480)
web:
	cd web && pnpm install --frozen-lockfile && pnpm dev

# собрать фронт в web/dist — его раздаёт `make run` на http://127.0.0.1:28480
web-build:
	cd web && pnpm install --frozen-lockfile && pnpm build
