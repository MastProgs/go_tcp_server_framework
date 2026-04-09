---
tags: [concept, protocol, flatbuffers]
status: active
updated: 2026-04-09
---
# Envelope

## 개요
모든 패킷의 공통 래퍼 구조. FlatBuffers로 정의되어 app_id, message_id, payload를 하나의 메시지 단위로 캡슐화한다.

## 왜 Envelope인가
v1 설계에서는 app_id/message_id를 raw binary 헤더에 넣었으나, "모든 통신은 FlatBuffers"라는 요구사항과의 일관성 + 스키마 일원화를 위해 FlatBuffers Envelope 방식으로 변경했다. 길이 prefix 4바이트만 raw이고, 나머지는 전부 FlatBuffers다.

## 스키마 위치
- 원본: `server/schemas/common/envelope.fbs`
- Go 생성: `server/schemas/common/generated/`
- Dart 생성: `dummy_client/lib/schemas/common/`

## 구조

| 필드 | FlatBuffers 타입 | Go 타입 | 설명 |
|------|-----------------|---------|------|
| app_id | ushort | uint16 | 대상 앱 (0=시스템 예약) |
| message_id | ushort | uint16 | 앱 내 핸들러 식별 |
| payload | [ubyte] | []byte | 내부 FlatBuffers 메시지 바이트 |

## 성능 특성
FlatBuffers는 zero-copy 접근이므로 Envelope에서 app_id/message_id를 읽는 비용은 오프셋 읽기 1회 수준. raw binary 읽기와 실질적 차이 없음.

## 관련 문서
- [[features/wire-protocol]] — 전체 와이어 포맷
- [[features/error-handling]] — ErrorResponse도 Envelope에 담겨 전송됨
- [[decisions]] — v1 → Envelope 변경 결정 근거
