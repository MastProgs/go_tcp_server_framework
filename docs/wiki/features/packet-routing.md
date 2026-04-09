---
tags: [feature, core, routing]
status: active
updated: 2026-04-09
---
# 패킷 라우팅

## 개요
수신된 패킷을 app_id + message_id 기반으로 적절한 핸들러에 전달한다.

## 관련 파일
- `server/core/packet/router.go` — 라우터 구현 + HandlerFunc/Session 인터페이스
- `server/core/packet/router_test.go` — 유닛 테스트

## 라우팅 테이블
`map[uint16]map[uint16]HandlerFunc` — app_id → message_id → 핸들러

## HandlerFunc 시그니처
```go
type HandlerFunc func(session Session, payload []byte) error
```

## Session 인터페이스 (packet 패키지)
```go
type Session interface {
    ID() uint64
    Send(appID uint16, msgID uint16, payload []byte) error
    Close()
}
```
핸들러는 이 인터페이스만 의존하여 `session` 패키지와의 순환 참조를 방지한다.

## 라우팅 동작
1. (app_id, message_id) 조합으로 핸들러 조회
2. **미등록 app_id**: 경고 로그 출력, 패킷 무시, 연결 유지
3. **미등록 message_id**: 동일하게 경고 + 무시
4. **핸들러 에러 반환**: ErrorResponse 자동 전송 (code=-1)
5. **핸들러 panic**: recover 후 ErrorResponse 전송, 서버 계속 동작

## 스레드 안전성
- 라우팅 테이블 접근: `sync.RWMutex`
- 핸들러 등록은 서버 시작 전에만 수행 (런타임 등록 없음)

## 관련 문서
- [[concepts/app-plugin-interface]] — 핸들러 등록 방법
- [[features/error-handling]] — 에러 응답 상세
- [[features/session-management]] — 읽기 루프에서 라우터 호출
- [[features/packet-flow-diagram]] — 라우팅 판단 흐름도 포함
