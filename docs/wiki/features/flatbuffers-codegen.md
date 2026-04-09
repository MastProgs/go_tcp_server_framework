---
tags: [feature, flatbuffers, codegen]
status: active
updated: 2026-04-09
---
# FlatBuffers 코드 생성

## 개요
FlatBuffers 스키마(.fbs)를 Go/Dart 코드로 변환하는 빌드 파이프라인. 스키마 원본 위치와 생성물 출력 경로를 명확히 분리한다.

## 관련 파일
- `scripts/generate_flatbuffers.ps1` — 기본 생성 스크립트 (PowerShell, Windows용)
- `scripts/generate_flatbuffers.bat` — 보조 생성 스크립트 (CMD batch, Windows용)
- `scripts/generate_flatbuffers.sh` — 보조 생성 스크립트 (bash)

## 스키마 원본 위치 규칙

| 종류 | 경로 | 예시 |
|------|------|------|
| 공통 스키마 | `server/schemas/common/*.fbs` | `envelope.fbs` |
| 앱별 스키마 | `server/apps/{앱}/schemas/{앱}.fbs` | `echo.fbs` |

`.fbs` 원본은 위 두 곳에만 존재한다. 중복 복사 금지.

## 생성물 출력 경로

| 원본 | Go 출력 | Dart 출력 |
|------|---------|-----------|
| `server/schemas/common/envelope.fbs` | `server/schemas/common/generated/` | `dummy_client/lib/schemas/common/` |
| `server/apps/echo/schemas/echo.fbs` | `server/apps/echo/schemas/generated/` | `dummy_client/lib/schemas/echo/` |

## 실행 방법
```powershell
# Windows — PowerShell (기본)
powershell -File scripts/generate_flatbuffers.ps1

# Windows — CMD batch (보조)
scripts\generate_flatbuffers.bat

# bash (보조)
bash scripts/generate_flatbuffers.sh
```

## 사전 조건
- `flatc` 컴파일러가 PATH에 존재해야 함
- flatc 옵션: `--go` (Go), `--dart` (Dart)

## 정책
- 생성된 코드는 git에 커밋한다 (flatc 미설치 환경에서도 빌드 가능)
- 스키마 변경이 없으면 스크립트 실행 불필요
- Dart 래퍼 파일(예: `envelope.dart`, `echo_request.dart`)은 수동 작성 — 생성물을 re-export하고 편의 함수 제공

## 관련 문서
- [[concepts/envelope]] — Envelope 스키마 설명
- [[features/echo-app]] — Echo 스키마 예시
- [[architecture]] — 디렉토리 구조
