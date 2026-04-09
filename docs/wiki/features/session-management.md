---
tags: [feature, core, session]
status: active
updated: 2026-04-09
---
# 세션 관리

## 개요
하나의 TCP 연결 = 하나의 세션. 세션 매니저가 모든 활성 세션의 생명주기를 추적하고, 읽기 루프에서 수신된 패킷을 라우터로 전달한다.

## 관련 파일
- `server/core/session/session.go` — 세션 구조체 (ID, Connection, Send, Close)
- `server/core/session/manager.go` — 세션 매니저 (생성, 추적, 종료 통지, CloseAll)
- `server/core/session/manager_test.go` — 유닛 테스트

## 세션 구조
- **ID**: uint64, 자동 증가 (atomic)
- **Connection**: network.Connection 참조
- **CreatedAt**: 연결 시각
- **Close()**: sync.Once로 이중 종료 방지

## 매니저 동작 흐름

### 새 연결 수락
1. Listener가 Connection 전달 → Manager.HandleConnection() 호출
2. 새 Session 생성 (ID 자동 부여)
3. 세션 맵에 저장 (`sync.RWMutex` 보호)
4. 읽기 고루틴 시작

### 읽기 루프 (readLoop)
1. connection.ReadEnvelope()로 바이트 수신
2. packet.ParseEnvelope()로 app_id, message_id, payload 추출
3. router.Route(session, app_id, message_id, payload) 호출
4. EOF 또는 에러 → 세션 종료 처리

### 세션 종료
1. 세션 맵에서 제거
2. 등록된 모든 앱에 OnSessionClosed(session) 통지
3. 연결 close

### Graceful Shutdown (CloseAll)
1. 모든 세션을 순회하며 Close() 호출
2. OnSessionClosed 콜백 동기적 실행
3. 이중 콜백 방지 보장

## 동시성 안전
- 세션 맵: `sync.RWMutex`
- 세션 Close: `sync.Once`
- Connection Write: `sync.Mutex`

## 관련 문서
- [[architecture]] — 전체 모듈 관계
- [[features/packet-routing]] — 읽기 루프에서 라우터로의 전달
- [[features/error-handling]] — 읽기 루프에서의 에러 처리
- [[features/packet-flow-diagram]] — 세션 종료 및 Graceful Shutdown 흐름도 포함
