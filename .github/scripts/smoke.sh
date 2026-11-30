#!/usr/bin/env bash
# Дымовая проверка запущенного приложения: миграции прошли, вход и защита работают.
# Нужны env: BASE (http://127.0.0.1:28480), SYS (http://127.0.0.1:28403), ADMIN_LOGIN, ADMIN_PASSWORD.
# Запуск локально: BASE=... SYS=... ADMIN_LOGIN=... ADMIN_PASSWORD=... bash .github/scripts/smoke.sh
set -euo pipefail

: "${BASE:?}" "${SYS:?}" "${ADMIN_LOGIN:?}" "${ADMIN_PASSWORD:?}"
JAR=$(mktemp)
HDR=$(mktemp)
BODY=$(mktemp)
trap 'rm -f "$JAR" "$HDR" "$BODY"' EXIT
fail=0

# expect NAME CODE METHOD PATH [BODY] [GREP]
expect() {
  local name=$1 want=$2 m=$3 p=$4 body=${5:-} grep_for=${6:-}
  local args=(-s -o "$BODY" -D "$HDR" -w '%{http_code}' -b "$JAR" -c "$JAR" -X "$m")
  [ -n "$body" ] && args+=(-H 'Content-Type: application/json' -d "$body")
  local code
  code=$(curl "${args[@]}" "$BASE$p")
  if [ "$code" = "$want" ] && { [ -z "$grep_for" ] || grep -q -- "$grep_for" "$BODY"; }; then
    echo "ok   $name"
  else
    echo "FAIL $name: code $code, want $want ${grep_for:+(+ «${grep_for}»)}"; head -c 300 "$BODY"; echo
    fail=1
  fi
}

# ждём старта (миграции + первый админ)
for _ in $(seq 1 60); do
  curl -sf "$SYS/healthcheck" >/dev/null && break
  sleep 1
done
curl -sf "$SYS/healthcheck" >/dev/null || { echo "FAIL healthcheck: приложение не поднялось"; exit 1; }
echo "ok   healthcheck"

expect "без входа → 401"                      401 GET  "/api/person?list_params.page_size=10" "" "not_authorized"
expect "нет такой ручки → 404"                404 GET  "/api/nope" "" "path_not_found"
expect "неверный пароль → 401"                401 POST "/api/auth/login" '{"login":"nobody","password":"wrong-password"}' "invalid_credentials"
expect "первый админ входит"                  200 POST "/api/auth/login" "{\"login\":\"$ADMIN_LOGIN\",\"password\":\"$ADMIN_PASSWORD\"}" '"role":"admin"'
grep -qi 'set-cookie: bd_session=.*httponly' "$HDR" && echo "ok   cookie HttpOnly" || { echo "FAIL cookie HttpOnly"; fail=1; }
grep -qi 'content-security-policy' "$HDR" && echo "ok   заголовок CSP" || { echo "FAIL заголовок CSP"; fail=1; }
expect "пароль из env → сначала сменить (403)" 403 GET  "/api/person?list_params.page_size=10" "" "must_change_password"
expect "кто я"                                200 GET  "/api/auth/me" "" '"must_change_password":true'

exit $fail
