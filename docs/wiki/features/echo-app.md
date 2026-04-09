---
tags: [feature, app, plugin]
status: active
updated: 2026-04-09
---
# Echo 앱

## 개요
플러그인 구조의 레퍼런스 구현. 수신한 메시지를 그대로 돌려보내는 Echo 서비스.

## 관련 파일
- `server/apps/echo/app.go` — App 인터페이스 구현 (AppID=1)
- `server/apps/echo/handler.go` — EchoRequest → EchoResponse 핸들러
- `server/apps/echo/schemas/echo.fbs` — FlatBuffers 스키마 원본
- `server/apps/echo/schemas/generated/` — flatc 생성 Go 코드
- `dummy_client/lib/screens/echo_test_screen.dart` — Flutter 측 테스트 위젯

## 설정값

| 이름 | 값 | 설명 |
|------|-----|------|
| AppID | 1 | Echo 앱 고유 식별자 |
| MsgIDEcho | 1 | EchoRequest/EchoResponse 메시지 ID |

## FlatBuffers 스키마

```fbs
table EchoRequest {
    message: string;
}

table EchoResponse {
    message: string;
}
```

## 동작 방식
1. 클라이언트가 Envelope(app_id=1, message_id=1, payload=EchoRequest) 전송
2. 라우터가 Echo 앱 핸들러로 payload 전달
3. 핸들러: payload → EchoRequest 디코딩 → message 추출
4. 동일 message로 EchoResponse 생성
5. session.Send(appID=1, msgID=1, EchoResponse 바이트) 응답

## 새 앱 추가 시 참고
이 앱의 구조(app.go + handler.go + schemas/)를 템플릿으로 사용한다. 상세 규약은 [[concepts/app-plugin-interface]] 참조.

## 관련 문서
- [[concepts/app-plugin-interface]] — 플러그인 인터페이스 규약
- [[features/wire-protocol]] — 와이어 프로토콜
- [[features/flutter-dummy-client]] — 클라이언트에서 Echo 테스트하는 방법
- [[features/packet-flow-diagram]] — Echo 앱 기반 전체 패킷 흐름 시각화
