#!/usr/bin/env bash
set -euo pipefail

# -------- Base URL detection --------
BASE_DEFAULT="http://localhost:${PORT:-8080}"
BASE="${BASE:-$BASE_DEFAULT}"

# optional: -b http://localhost:9000
while getopts "b:" opt; do
  case "$opt" in
    b) BASE="$OPTARG" ;;
  esac
done

say() { echo -e "\n=== $* ==="; }
json() { jq -c . 2>/dev/null || cat; }

# -------- Helpers --------

# +7XXXXXXXXXX (ровно 10 цифр после +7)
rand_phone_plus7() {
  # начинаем с +79, затем еще 9 цифр (итого 10 цифр после +7)
  local digits=""
  while [ ${#digits} -lt 9 ]; do
    digits="${digits}$((RANDOM % 10))"
  done
  echo "+79${digits}"
}

# 8XXXXXXXXXX (ровно 10 цифр после 8)
rand_phone_8() {
  local digits=""
  while [ ${#digits} -lt 10 ]; do
    digits="${digits}$((RANDOM % 10))"
  done
  echo "8${digits}"
}

post_courier() {
  local name=$1 phone=$2 status=$3
  local resp code cid
  resp=$(mktemp)
  code=$(curl -s -o "$resp" -w "%{http_code}" -X POST "$BASE/courier" \
    -H 'Content-Type: application/json' \
    -d "{\"name\":\"$name\",\"phone\":\"$phone\",\"status\":\"$status\"}")

  echo "POST code=$code" >&2
  cat "$resp" >&2; echo >&2

  if [ "$code" != "201" ]; then
    rm -f "$resp"
    return 1
  fi

  cid=$(jq -r .id < "$resp" 2>/dev/null || sed -n 's/.*"id":\([0-9]\+\).*/\1/p' "$resp")
  rm -f "$resp"
  if [ -z "$cid" ]; then
    echo "no id parsed" >&2
    return 1
  fi
  echo "$cid"
}

# -------- Smoke --------

say "BASE = $BASE"
say "PING / HEALTHCHECK"
curl -s -o /dev/null -w "ping: %{http_code}\n" "$BASE/ping"
curl -s -o /dev/null -w "health: %{http_code}\n" -I "$BASE/healthcheck"

say "POST 201 (валидные name/phone/status)"
PHONE_PLUS7=$(rand_phone_plus7)     # соответствует ^\+7\d{10}$
CID=$(post_courier "Антон Тест" "$PHONE_PLUS7" "available")
echo "CID=$CID"

say "GET 200"
curl -i "$BASE/courier/$CID"

say "GET 404"
curl -i "$BASE/courier/999999"

say "GET 400 (нечисловой id)"
curl -i "$BASE/courier/abc"

say "GET /couriers 200"
curl -i "$BASE/couriers"

say "POST 409 duplicate (тот же номер)"
curl -i -X POST "$BASE/courier" -H 'Content-Type: application/json' \
  -d "{\"name\":\"Дубликат\",\"phone\":\"$PHONE_PLUS7\",\"status\":\"available\"}"

say "POST 400 no phone"
curl -i -X POST "$BASE/courier" -H 'Content-Type: application/json' \
  -d '{"name":"Без Телефона","status":"available"}'

say "POST 400 bad phone (+7123)"
curl -i -X POST "$BASE/courier" -H 'Content-Type: application/json' \
  -d '{"name":"Плохой Номер","phone":"+7123","status":"available"}'

say "POST 400 bad phone (случайная мусорная строка)"
curl -i -X POST "$BASE/courier" -H 'Content-Type: application/json' \
  -d '{"name":"Плохой Номер 2","phone":"bad","status":"available"}'

say "POST 400 bad status"
curl -i -X POST "$BASE/courier" -H 'Content-Type: application/json' \
  -d "{\"name\":\"Статус Мимо\",\"phone\":\"$(rand_phone_plus7)\",\"status\":\"zzz\"}"

say "POST 400 bad name (слишком короткое: 'A')"
curl -i -X POST "$BASE/courier" -H 'Content-Type: application/json' \
  -d "{\"name\":\"A\",\"phone\":\"$(rand_phone_plus7)\",\"status\":\"available\"}"

say "POST 201 с номером формата 8XXXXXXXXXX"
PHONE_8=$(rand_phone_8)            # соответствует ^8\d{10}$
CID2=$(post_courier "Жора Мирный" "$PHONE_8" "busy")
echo "CID2=$CID2"

say "PUT 200 (частичное обновление — как PATCH логика)"
curl -i -X PUT "$BASE/courier" -H 'Content-Type: application/json' \
  -d "{\"id\":$CID,\"status\":\"paused\"}"

say "PUT 400 bad id"
curl -i -X PUT "$BASE/courier" -H 'Content-Type: application/json' \
  -d "{\"id\":0,\"name\":\"X\",\"phone\":\"$(rand_phone_plus7)\",\"status\":\"busy\"}"

say "PUT 400 bad phone"
curl -i -X PUT "$BASE/courier" -H 'Content-Type: application/json' \
  -d "{\"id\":$CID,\"phone\":\"bad\"}"

say "PUT 400 bad status"
curl -i -X PUT "$BASE/courier" -H 'Content-Type: application/json' \
  -d "{\"id\":$CID,\"status\":\"zzz\"}"

say "PUT 400 bad name (одна буква)"
curl -i -X PUT "$BASE/courier" -H 'Content-Type: application/json' \
  -d "{\"id\":$CID,\"name\":\"A\"}"

say "PUT 404 not found id"
curl -i -X PUT "$BASE/courier" -H 'Content-Type: application/json' \
  -d "{\"id\":999999,\"name\":\"Кто Я\",\"phone\":\"$(rand_phone_plus7)\",\"status\":\"busy\"}"