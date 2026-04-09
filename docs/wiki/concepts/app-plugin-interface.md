---
tags: [concept, plugin, interface]
status: active
updated: 2026-04-09
---
# 앱 플러그인 인터페이스

## 개요
모든 앱이 구현해야 하는 인터페이스 규약. 프레임워크 코어(`core/`)와 비즈니스 로직(`apps/`)을 분리하는 핵심 경계.

## 관련 파일
- `server/core/app/registry.go` — App 인터페이스 + Registry 구현

## App 인터페이스 (Go)
```go
type App interface {
    AppID() uint16
    Handlers() map[uint16]packet.HandlerFunc
    OnSessionClosed(session *session.Session)
}
```

| 메서드 | 역할 |
|--------|------|
| `AppID()` | 앱 고유 ID 반환. 1 이상 (0은 시스템 예약) |
| `Handlers()` | message_id → HandlerFunc 매핑 반환 |
| `OnSessionClosed()` | 세션 종료 시 정리 로직 (빈 구현 가능) |

## 등록 방법
`server/cmd/server/main.go`에서 명시적 등록:
```go
registry.Register(echo.New())  // Echo 앱 등록
// 새 앱: registry.Register(newapp.New())
```

## 충돌 검사
동일 app_id로 중복 등록 시 panic. 서버 시작 전에 발견된다.

## 새 앱 추가 절차
1. `server/apps/{앱이름}/` 폴더 생성
2. `server/apps/{앱이름}/app.go` — App 인터페이스 구현
3. `server/apps/{앱이름}/handler.go` — 메시지별 핸들러
4. `server/apps/{앱이름}/schemas/{앱이름}.fbs` — FlatBuffers 스키마
5. 코드 생성 스크립트 실행
6. `server/cmd/server/main.go`에서 import + Register 1줄 추가

앱 제거: 6번 삭제 + 앱 폴더 삭제 + `dummy_client/lib/schemas/{앱이름}/` 삭제.

## 설계 근거
- 명시적 등록 방식 채택 (Go init() 자동등록 대신) — 어떤 앱이 로드되는지 main.go만 보면 확인 가능
- 정적 컴파일 기반 — 런타임 동적 로딩 아님
- 상세 근거는 [[decisions]] 참조

## 관련 문서
- [[features/echo-app]] — 레퍼런스 구현
- [[features/packet-routing]] — 핸들러가 등록되는 라우터
- [[architecture]] — 전체 구조에서의 위치
