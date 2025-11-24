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

rand_phone_plus7() {
  local digits=""
  while [ ${#digits} -lt 9 ]; do
    digits="${digits}$((RANDOM % 10))"
  done
  echo "+79${digits}"
}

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

  echo "POST /courier code=$code" >&2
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

post_courier_typed() {
  # name, phone, status, transport_type
  local name=$1 phone=$2 status=$3 transport=$4
  local resp code cid
  resp=$(mktemp)
  code=$(curl -s -o "$resp" -w "%{http_code}" -X POST "$BASE/courier" \
    -H 'Content-Type: application/json' \
    -d "{\"name\":\"$name\",\"phone\":\"$phone\",\"status\":\"$status\",\"transport_type\":\"$transport\"}")

  echo "POST /courier (typed=$transport) code=$code" >&2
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

post_assign() {
  local order_id=$1
  local resp code cid
  resp=$(mktemp)
  code=$(curl -s -o "$resp" -w "%{http_code}" -X POST "$BASE/delivery/assign" \
    -H 'Content-Type: application/json' \
    -d "{\"order_id\":\"$order_id\"}")

  echo "POST /delivery/assign code=$code" >&2
  cat "$resp" >&2; echo >&2

  if [ "$code" != "200" ]; then
    rm -f "$resp"
    return 1
  fi

  cid=$(jq -r .courier_id < "$resp" 2>/dev/null || sed -n 's/.*"courier_id":\([0-9]\+\).*/\1/p' "$resp")
  rm -f "$resp"
  if [ -z "$cid" ]; then
    echo "no courier_id parsed" >&2
    return 1
  fi
  echo "$cid"
}

post_unassign() {
  local order_id=$1
  local resp code cid
  resp=$(mktemp)
  code=$(curl -s -o "$resp" -w "%{http_code}" -X POST "$BASE/delivery/unassign" \
    -H 'Content-Type: application/json' \
    -d "{\"order_id\":\"$order_id\"}")

  echo "POST /delivery/unassign code=$code" >&2
  cat "$resp" >&2; echo >&2

  if [ "$code" != "200" ]; then
    rm -f "$resp"
    return 1
  fi

  cid=$(jq -r .courier_id < "$resp" 2>/dev/null || sed -n 's/.*"courier_id":\([0-9]\+\).*/\1/p' "$resp")
  rm -f "$resp"
  if [ -z "$cid" ]; then
    echo "no courier_id parsed from unassign" >&2
    return 1
  fi
  echo "$cid"
}

disable_courier() {
  local id=${1:-}
  if [ -z "$id" ]; then
    return 0
  fi
  # глушим ошибки, это вспомогательная штука
  curl -s -o /dev/null -X PUT "$BASE/courier" \
    -H 'Content-Type: application/json' \
    -d "{\"id\":$id,\"status\":\"paused\"}" || true
}

pause_all_but() {
  # переводим всех курьеров в paused, кроме указанного
  local keep_id=$1

  # паузим всех, кроме keep_id
  curl -s "$BASE/couriers" | jq -r '.[].id' | while read -r id; do
    [ -z "$id" ] && continue
    if [ "$id" != "$keep_id" ]; then
      disable_courier "$id"
    fi
  done

  # а keep_id явно делаем available, чтобы он точно был кандидатом для assign
  curl -s -o /dev/null -X PUT "$BASE/courier" \
    -H 'Content-Type: application/json' \
    -d "{\"id\":$keep_id,\"status\":\"available\"}" || true
}

print_deadline_diff() {
  # label, delivery_deadline
  local label=$1
  local dl=$2

  if [ -z "$dl" ] || [ "$dl" = "null" ]; then
    echo "$label: no delivery_deadline to analyze"
    return 0
  fi

  local now_ts dl_ts
  now_ts=$(date -u +%s 2>/dev/null || echo "")
  dl_ts=$(date -u -d "$dl" +%s 2>/dev/null || echo "")

  if [ -z "$now_ts" ] || [ -z "$dl_ts" ]; then
    echo "$label: cannot parse time"
    return 0
  fi

  local diff_s=$((dl_ts - now_ts))
  local diff_m=$((diff_s / 60))

  echo "$label: approx diff from now = ${diff_m} min (${diff_s} sec)"
}

# -------- Smoke --------

say "BASE = $BASE"
say "PING / HEALTHCHECK"
curl -s -o /dev/null -w "ping: %{http_code}\n" "$BASE/ping"
curl -s -o /dev/null -w "health: %{http_code}\n" -I "$BASE/healthcheck"

say "POST 201 (валидные name/phone/status)"
PHONE_PLUS7=$(rand_phone_plus7)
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
PHONE_8=$(rand_phone_8)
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

# -------- DELIVERY ASSIGN / UNASSIGN --------

say "DELIVERY ASSIGN: подготавливаем отдельного available курьера"
ASSIGN_PHONE=$(rand_phone_plus7)
ASSIGN_COURIER_ID=$(post_courier "Курьер Доставкин" "$ASSIGN_PHONE" "available")
echo "ASSIGN_COURIER_ID=$ASSIGN_COURIER_ID"

# Уникальный order_id на каждый прогон
ORDER_ID_OK="order-assign-$$-$RANDOM-$RANDOM"

say "POST /delivery/assign 200 (happy path)"
ASSIGNED_CID=$(post_assign "$ORDER_ID_OK")
echo "ASSIGNED_COURIER_ID=$ASSIGNED_CID"

say "GET /courier/{id} после assign (ожидаем status=busy)"
curl -i "$BASE/courier/$ASSIGNED_CID"

say "POST /delivery/assign 409 (duplicate order_id для того же заказа)"
curl -i -X POST "$BASE/delivery/assign" -H 'Content-Type: application/json' \
  -d "{\"order_id\":\"$ORDER_ID_OK\"}"

say "POST /delivery/assign 400 (отсутствует order_id)"
curl -i -X POST "$BASE/delivery/assign" -H 'Content-Type: application/json' \
  -d '{}'

say "POST /delivery/unassign 200 (happy path — снимаем курьера с заказа)"
UNASSIGNED_CID=$(post_unassign "$ORDER_ID_OK")
echo "UNASSIGNED_COURIER_ID=$UNASSIGNED_CID"

say "GET /courier/{id} после unassign (ожидаем status=available)"
curl -i "$BASE/courier/$UNASSIGNED_CID"

say "POST /delivery/unassign 404 (несуществующий order_id)"
curl -i -X POST "$BASE/delivery/unassign" -H 'Content-Type: application/json' \
  -d '{"order_id":"non-existing-order-for-404"}'

say "POST /delivery/unassign 400 (отсутствует order_id)"
curl -i -X POST "$BASE/delivery/unassign" -H 'Content-Type: application/json' \
  -d '{}'

# -------- DELIVERY DEADLINES (визуальная проверка по транспортам) --------

say "DELIVERY DEADLINES: создаём по одному курьеру каждого типа"

ONFOOT_PHONE=$(rand_phone_plus7)
SCOOTER_PHONE=$(rand_phone_plus7)
CAR_PHONE=$(rand_phone_plus7)

CID_ONFOOT=$(post_courier_typed "Deadline Пешком" "$ONFOOT_PHONE" "available" "on_foot")
CID_SCOOTER=$(post_courier_typed "Deadline Самокат" "$SCOOTER_PHONE" "available" "scooter")
CID_CAR=$(post_courier_typed "Deadline Машина" "$CAR_PHONE" "available" "car")

echo "CID_ONFOOT=$CID_ONFOOT"
echo "CID_SCOOTER=$CID_SCOOTER"
echo "CID_CAR=$CID_CAR"

# on_foot — ~30 минут
say "ASSIGN on_foot — ожидаем дедлайн ≈ now +30m"
pause_all_but "$CID_ONFOOT"
ORDER_ONFOOT="order-deadline-onfoot-$$-$RANDOM"
RESP_ONFOOT=$(mktemp)
curl -s -o "$RESP_ONFOOT" -w "HTTP_CODE=%{http_code}\n" \
  -X POST "$BASE/delivery/assign" \
  -H 'Content-Type: application/json' \
  -d "{\"order_id\":\"$ORDER_ONFOOT\"}"

echo "on_foot assign response:"
cat "$RESP_ONFOOT" | json; echo

DL_ONFOOT=$(jq -r .delivery_deadline < "$RESP_ONFOOT" 2>/dev/null || echo "")
CID_ASSIGNED_ONFOOT=$(jq -r .courier_id < "$RESP_ONFOOT" 2>/dev/null || echo "")
[ -n "$CID_ASSIGNED_ONFOOT" ] && echo "courier_id (on_foot) = $CID_ASSIGNED_ONFOOT (ожидаем $CID_ONFOOT)"
[ -n "$DL_ONFOOT" ] && echo "delivery_deadline (on_foot) = $DL_ONFOOT"
print_deadline_diff "on_foot" "$DL_ONFOOT"
rm -f "$RESP_ONFOOT"

# scooter — ~15 минут
say "ASSIGN scooter — ожидаем дедлайн ≈ now +15m"
pause_all_but "$CID_SCOOTER"
ORDER_SCOOTER="order-deadline-scooter-$$-$RANDOM"
RESP_SCOOTER=$(mktemp)
curl -s -o "$RESP_SCOOTER" -w "HTTP_CODE=%{http_code}\n" \
  -X POST "$BASE/delivery/assign" \
  -H 'Content-Type: application/json' \
  -d "{\"order_id\":\"$ORDER_SCOOTER\"}"

echo "scooter assign response:"
cat "$RESP_SCOOTER" | json; echo

DL_SCOOTER=$(jq -r .delivery_deadline < "$RESP_SCOOTER" 2>/dev/null || echo "")
CID_ASSIGNED_SCOOTER=$(jq -r .courier_id < "$RESP_SCOOTER" 2>/dev/null || echo "")
[ -n "$CID_ASSIGNED_SCOOTER" ] && echo "courier_id (scooter) = $CID_ASSIGNED_SCOOTER (ожидаем $CID_SCOOTER)"
[ -n "$DL_SCOOTER" ] && echo "delivery_deadline (scooter) = $DL_SCOOTER"
print_deadline_diff "scooter" "$DL_SCOOTER"
rm -f "$RESP_SCOOTER"

# car — ~5 минут
say "ASSIGN car — ожидаем дедлайн ≈ now +5m"
pause_all_but "$CID_CAR"
ORDER_CAR="order-deadline-car-$$-$RANDOM"
RESP_CAR=$(mktemp)
curl -s -o "$RESP_CAR" -w "HTTP_CODE=%{http_code}\n" \
  -X POST "$BASE/delivery/assign" \
  -H 'Content-Type: application/json' \
  -d "{\"order_id\":\"$ORDER_CAR\"}"

echo "car assign response:"
cat "$RESP_CAR" | json; echo

DL_CAR=$(jq -r .delivery_deadline < "$RESP_CAR" 2>/dev/null || echo "")
CID_ASSIGNED_CAR=$(jq -r .courier_id < "$RESP_CAR" 2>/dev/null || echo "")
[ -n "$CID_ASSIGNED_CAR" ] && echo "courier_id (car) = $CID_ASSIGNED_CAR (ожидаем $CID_CAR)"
[ -n "$DL_CAR" ] && echo "delivery_deadline (car) = $DL_CAR"
print_deadline_diff "car" "$DL_CAR"
rm -f "$RESP_CAR"

say "Сравни: on_foot ≈30m, scooter ≈15m, car ≈5m от текущего времени и между собой."

say "OVERDUE WATCHER: курьер должен сам освободиться после дедлайна"

# создаём отдельного курьера под тест
W_PHONE=$(rand_phone_plus7)
W_ID=$(post_courier "Watcher Курьер" "$W_PHONE" "available")
echo "WATCHER_COURIER_ID=$W_ID"

# назначаем на него заказ
ORDER_W="order-watcher-$$-$RANDOM"
W_ASSIGNED_ID=$(post_assign "$ORDER_W")
echo "ASSIGNED_TO=$W_ASSIGNED_ID (ожидаем $W_ID)"

echo "Статус сразу после assign (должен быть busy):"
curl -s "$BASE/courier/$W_ASSIGNED_ID" | jq .

# ждём, пока:
#   1) deadline пройдёт
#   2) фоновой воркер успеет сработать
# см. ниже про временные значения дедлайна и интервала
echo "Ждём 20 секунд, чтобы дедлайн точно прошёл и воркер отработал..."
sleep 20

echo "Статус после ожидания (должен стать available):"
curl -s "$BASE/courier/$W_ASSIGNED_ID" | jq .

say "FAIR ASSIGN: новый заказ должен уйти курьеру с меньшим количеством доставленных заказов"

# создаём двух available курьеров
FAIR_PHONE1=$(rand_phone_plus7)
FAIR_PHONE2=$(rand_phone_plus7)

FAIR_ID1=$(post_courier "Fair Один" "$FAIR_PHONE1" "available")
FAIR_ID2=$(post_courier "Fair Два" "$FAIR_PHONE2" "available")

echo "FAIR_ID1=$FAIR_ID1"
echo "FAIR_ID2=$FAIR_ID2"

# делаем так, чтобы первый получил свой "первый заказ"
say "Первый заказ: оставляем доступным только FAIR_ID1"
pause_all_but "$FAIR_ID1"
ORDER_FAIR1="order-fair-1-$$-$RANDOM"
ASSIGNED1=$(post_assign "$ORDER_FAIR1")
echo "Первый заказ назначен курьеру: $ASSIGNED1 (ожидаем $FAIR_ID1)"

echo "Ждём, пока этот заказ станет 'доставленным' (deadline < now) и воркер освободит курьера"
sleep 20

# теперь делаем ОБОИХ доступными кандидатами
say "Делаем обоих курьеров доступными"
curl -s -o /dev/null -X PUT "$BASE/courier" \
  -H 'Content-Type: application/json' \
  -d "{\"id\":$FAIR_ID1,\"status\":\"available\"}" || true

curl -s -o /dev/null -X PUT "$BASE/courier" \
  -H 'Content-Type: application/json' \
  -d "{\"id\":$FAIR_ID2,\"status\":\"available\"}" || true

# второй заказ — ожидаем, что он улетит FAIR_ID2, т.к. у него 0 доставленных заказов
say "Второй заказ: оба available, но у FAIR_ID1 уже есть 1 завершённая доставка"
ORDER_FAIR2="order-fair-2-$$-$RANDOM"
ASSIGNED2=$(post_assign "$ORDER_FAIR2")
echo "Второй заказ назначен курьеру: $ASSIGNED2 (ожидаем $FAIR_ID2)"

