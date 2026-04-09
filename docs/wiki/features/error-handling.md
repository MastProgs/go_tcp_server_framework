---
tags: [feature, core, error]
status: active
updated: 2026-04-09
---
# 에러 처리

## 개요
프레임워크 수준의 에러 처리. 핸들러 에러와 panic을 ErrorResponse로 변환하여 클라이언트에 자동 전송한다. malformed Envelope이나 미등록 패킷은 로그만 남기고 무시한다. 16MB 초과 패킷만 연결을 종료한다.

## 관련 파일
- `server/core/packet/router.go` — 핸들러 에러/panic → ErrorResponse 자동 전송 (유일한 ErrorResponse 전송 경로)
- `server/core/session/manager.go` — malformed Envelope 파싱 실패 → 경고 로그 후 무시
- `server/core/network/connection.go` — 16MB 초과 → 읽기 에러 반환 → 연결 종료
- `server/core/packet/packet.go` — BuildErrorResponse, ParseErrorResponse
- `server/schemas/common/envelope.fbs` — ErrorResponse 스키마
- `dummy_client/lib/screens/home_screen.dart` — 에러 로그 표시 (빨간색)

## ErrorResponse 규약

| 항목 | 값 |
|------|-----|
| app_id | 0 (시스템 예약) |
| message_id | 0 |
| payload | ErrorResponse FlatBuffers 바이트 |

```fbs
table ErrorResponse {
    code: int;       // 에러 코드 (-1 = 일반 에러)
    message: string; // 에러 설명
}
```

## 에러 발생 시나리오

| 시나리오 | 처리 위치 | 서버 동작 | ErrorResponse 전송 | 연결 |
|----------|----------|----------|-------------------|------|
| 핸들러가 error 반환 | `packet/router.go` | ErrorResponse(code=-1, msg=에러문자열) 전송 | **O** | 유지 |
| 핸들러 panic | `packet/router.go` | recover → ErrorResponse 전송 | **O** | 유지 |
| 미등록 app_id/message_id | `packet/router.go` | 경고 로그 출력, 패킷 무시 | X | 유지 |
| malformed Envelope 파싱 실패 | `session/manager.go` | 경고 로그 출력, 패킷 무시 (continue) | X | 유지 |
| Envelope 크기 16MB 초과 | `network/connection.go` | 읽기 에러 → 읽기 루프 종료 | X | **종료** |

## 클라이언트 측 처리
- app_id=0 수신 시 ErrorResponse로 디코딩
- 로그 리스트에 빨간색(#F44336)으로 표시
- 상세 보기 다이얼로그에서 code, message 필드 확인 가능

## 관련 문서
- [[features/wire-protocol]] — 에러 응답 와이어 포맷
- [[features/packet-routing]] — 라우터에서 에러 처리 흐름
- [[features/flutter-dummy-client]] — 클라이언트 에러 표시
- [[features/packet-flow-diagram]] — 에러 시나리오별 시퀀스 다이어그램 포함
