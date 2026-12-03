#! /bin/bash

if [[ $# -ne 1 || ! "$1" =~ ^[0-9]+$ ]]; then
  echo "Usage ./new.sh {day}"
  exit 1
fi

YEAR=2026
DAY="$(printf '%02d' "$((10#$1))")"
DIR="${YEAR}/day-${DAY}"
TEMPLATE="$(dirname "$0")/templates/main.go.tmpl"

mkdir -p "${DIR}"

for PART in 1 2; do
  if [[ ! -e "${DIR}/day-${DAY}-${PART}.go" ]]; then
    sed "s|{{INPUT}}|./${DIR}/test-${PART}.txt|" "${TEMPLATE}" >"${DIR}/day-${DAY}-${PART}.go"
  fi
done

for FILE in input.txt test-1.txt test-2.txt; do
  if [[ ! -e "${DIR}/${FILE}" ]]; then
    echo "" >>"${DIR}/${FILE}"
  fi
done
