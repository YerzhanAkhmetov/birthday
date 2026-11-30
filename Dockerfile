# Сборка в три этапа: node собирает фронт, golang — бинарник → в маленький alpine кладём только их, миграции и доки.

# фронт: зависимости строго по lockfile, сборка с проверкой типов (vue-tsc)
FROM node:24-alpine AS web
WORKDIR /web
RUN npm install -g pnpm@10.29.2
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

FROM golang:1.26-alpine AS build
WORKDIR /src
# зависимости отдельным слоем — пересобираются, только когда меняется go.mod/go.sum
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/svc ./cmd/

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata curl \
    && addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=build /out/svc ./svc
# без migrations/ приложение стартует с пустой БД (только WARN в логе) — копируем обязательно
COPY migrations ./migrations
COPY docs ./docs
# собранный сайт: Go раздаёт его на том же порту, что и /api (internal/app/spa.go ищет ./web-dist)
COPY --from=web /web/dist ./web-dist
# не root: взлом приложения не даёт root внутри контейнера
USER app
EXPOSE 28480 28403
CMD ["./svc"]
