---
tags: [feature, protocol, core]
status: active
updated: 2026-04-09
---
# 와이어 프로토콜

## 개요
모든 TCP 통신은 4바이트 길이 prefix + FlatBuffers Envelope 포맷을 사용한다. 메시지 의미 단위(app_id, message_id)가 FlatBuffers 스키마 안에 정의되어 "모든 통신은 FlatBuffers"라는 요구사항을 충족한다.

## 관련 파일
- `server/schemas/common/envelope.fbs` — Envelope + ErrorResponse 스키마 원본
- `server/core/packet/packet.go` — Go 측 Envelope 생성/파싱 헬퍼
- `server/core/network/connection.go` — TCP 프레이밍 (길이 prefix 읽기/쓰기)
- `dummy_client/lib/tcp/packet.dart` — Dart 측 패킷 파서 + Envelope 빌더

## 패킷 포맷

```
[4바이트: Envelope 길이 (uint32, big-endian)]   ← TCP 프레이밍 전용
[N바이트: FlatBuffers Envelope]                 ← 아래 참조
```

## Envelope 스키마

```fbs
table Envelope {
    app_id: ushort;      // 대상 앱 플러그인 (0 = 시스템 예약)
    message_id: ushort;  // 앱 내 핸들러 식별
    payload: [ubyte];    // 내부 FlatBuffers 메시지 바이트
}

table ErrorResponse {
    code: int;           // 에러 코드 (-1 = 일반 에러)
    message: string;     // 에러 설명
}
```

## 프로토콜 규칙

| 규칙 | 값 |
|------|-----|
| 길이 필드 | Envelope 바이트 크기 (4바이트 prefix 자체 제외) |
| 최대 크기 | 16MB (16,777,216 바이트). 초과 시 연결 종료 |
| 바이트 오더 | 길이 prefix: big-endian. Envelope 내부: FlatBuffers 기본 리틀엔디안 |
| 빈 payload | 허용 (payload 벡터 길이 0) |
| 에러 응답 | app_id=0, message_id=0, payload에 ErrorResponse 바이트 |
| 앱 바인딩 | 없음. 하나의 TCP 연결에서 매 패킷마다 다른 app_id 사용 가능 |

## 수신 흐름
1. 4바이트 읽기 → Envelope 크기 확인 (16MB 초과 시 연결 종료)
2. 크기만큼 바이트 읽기 → FlatBuffers Envelope 디코딩
3. app_id, message_id 추출 → 라우터에 전달
4. 라우터가 핸들러에 payload 바이트 전달

## 관련 문서
- [[concepts/envelope]] — Envelope 개념 설명
- [[features/error-handling]] — 에러 응답 규약
- [[features/packet-routing]] — 라우팅 상세
- [[features/packet-flow-diagram]] — 전체 패킷 흐름 시각화 (Mermaid 다이어그램)
