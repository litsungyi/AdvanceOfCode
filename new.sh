#! /bin/bash

if [[ $# -ne 1 ]]; then
  echo "Usage ./new.sh {day}"
  exit 1
fi

source "$(dirname "$0")/env.sh"

TEMPLATE="${ROOT}/templates/${PROG_LANG}.tmpl"

mkdir -p "${DIR}"

for PART in 1 2; do
  if [[ ! -e "${DIR}/day-${DAY}-${PART}.${EXT}" ]]; then
    sed "s|{{INPUT}}|./${DIR}/test-${PART}.txt|" "${TEMPLATE}" >"${DIR}/day-${DAY}-${PART}.${EXT}"
  fi
done

for FILE in input.txt test-1.txt test-2.txt; do
  if [[ ! -e "${DIR}/${FILE}" ]]; then
    echo "" >>"${DIR}/${FILE}"
  fi
done
