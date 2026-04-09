#!/bin/bash
# AI-NOTE-OWNER: FlatBuffers 코드 생성 스크립트 (bash, 보조).
# flatc가 PATH에 있어야 한다.
# 사용법: bash scripts/generate_flatbuffers.sh
#
# AI-NOTE-OWNER: .fbs에 namespace를 쓰지 않으므로, 출력 디렉토리에 바로 파일이 생성된다.
# Go: --go-namespace generated 옵션으로 package명을 맞춘다.
# Dart: flatc가 {schema}_generated.dart를 직접 출력한다.
#       래퍼 파일(envelope.dart 등)이 생성물을 re-export하므로 import 경로가 유지된다.

set -euo pipefail

PROJECT_ROOT="$(cd "$(dirname "$0")/.." && pwd)"

# flatc 존재 확인
if ! command -v flatc &> /dev/null; then
    echo "오류: flatc가 PATH에 없습니다. FlatBuffers 컴파일러를 설치하세요."
    exit 1
fi

echo "=== FlatBuffers 코드 생성 시작 ==="

# 1. 공통 스키마 → Go + Dart
COMMON_SCHEMA_DIR="${PROJECT_ROOT}/server/schemas/common"
COMMON_GO_OUT="${COMMON_SCHEMA_DIR}/generated"
COMMON_DART_OUT="${PROJECT_ROOT}/dummy_client/lib/schemas/common"

echo "[공통] envelope.fbs -> Go (${COMMON_GO_OUT})"
mkdir -p "${COMMON_GO_OUT}"
flatc --go --go-namespace generated -o "${COMMON_GO_OUT}" "${COMMON_SCHEMA_DIR}/envelope.fbs"

echo "[공통] envelope.fbs -> Dart (${COMMON_DART_OUT})"
mkdir -p "${COMMON_DART_OUT}"
flatc --dart -o "${COMMON_DART_OUT}" "${COMMON_SCHEMA_DIR}/envelope.fbs"

# 2. 앱별 스키마 → Go + Dart
APPS_DIR="${PROJECT_ROOT}/server/apps"

for APP_DIR in "${APPS_DIR}"/*/; do
    APP_NAME=$(basename "${APP_DIR}")
    SCHEMA_DIR="${APP_DIR}schemas"

    if [ ! -d "${SCHEMA_DIR}" ]; then
        continue
    fi

    for FBS_FILE in "${SCHEMA_DIR}"/*.fbs; do
        [ -f "${FBS_FILE}" ] || continue
        FBS_NAME=$(basename "${FBS_FILE}")
        GO_OUT="${SCHEMA_DIR}/generated"
        DART_OUT="${PROJECT_ROOT}/dummy_client/lib/schemas/${APP_NAME}"

        echo "[${APP_NAME}] ${FBS_NAME} -> Go (${GO_OUT})"
        mkdir -p "${GO_OUT}"
        flatc --go --go-namespace generated -o "${GO_OUT}" "${FBS_FILE}"

        echo "[${APP_NAME}] ${FBS_NAME} -> Dart (${DART_OUT})"
        mkdir -p "${DART_OUT}"
        flatc --dart -o "${DART_OUT}" "${FBS_FILE}"
    done
done

echo "=== FlatBuffers 코드 생성 완료 ==="
