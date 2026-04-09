package session

import (
	"log"
	"sync"

	"go_tcp_server_framework/server/core/network"
	"go_tcp_server_framework/server/core/packet"
)

// SessionClosedHandler는 세션 종료 시 호출되는 콜백 타입이다.
type SessionClosedHandler func(session *Session)

// Manager는 활성 세션을 추적하고 생명주기를 관리한다.
type Manager struct {
	mu               sync.RWMutex
	sessions         map[uint64]*Session
	router           *packet.Router
	onSessionClosed  []SessionClosedHandler
}

// NewManager는 Router와 연동되는 세션 매니저를 생성한다.
func NewManager(router *packet.Router) *Manager {
	return &Manager{
		sessions: make(map[uint64]*Session),
		router:   router,
	}
}

// OnSessionClosed는 세션 종료 콜백을 등록한다.
func (m *Manager) OnSessionClosed(handler SessionClosedHandler) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onSessionClosed = append(m.onSessionClosed, handler)
}

// HandleConnection은 새 TCP 연결을 처리한다.
// AI-NOTE-OWNER: Listener의 ConnHandler로 사용된다. 세션 생성 → 읽기 루프 시작.
func (m *Manager) HandleConnection(conn *network.Connection) {
	sess := NewSession(conn)

	m.mu.Lock()
	m.sessions[sess.ID()] = sess
	m.mu.Unlock()

	log.Printf("[세션] 연결됨: session=%d, addr=%s", sess.ID(), sess.RemoteAddr())

	// 읽기 루프 (현재 고루틴에서 실행 — Listener가 이미 go로 호출)
	m.readLoop(sess)

	// 읽기 루프 종료 = 연결 끊김
	m.removeSession(sess)
}

// readLoop는 세션의 Envelope을 반복적으로 읽고 Router에 전달한다.
func (m *Manager) readLoop(sess *Session) {
	for {
		data, err := sess.ReadEnvelope()
		if err != nil {
			log.Printf("[세션] 읽기 종료: session=%d, err=%v", sess.ID(), err)
			return
		}

		// AI-NOTE-OWNER: malformed Envelope 방어 — 파싱 실패 시 경고 로그만 남기고
		// 해당 패킷을 무시하며, 연결은 유지한다. 서버가 죽으면 안 된다.
		appID, msgID, payload, parseErr := packet.ParseEnvelope(data)
		if parseErr != nil {
			log.Printf("[경고] Envelope 파싱 실패: session=%d, err=%v", sess.ID(), parseErr)
			continue
		}

		log.Printf("[수신] session=%d, app_id=%d, message_id=%d, payload_len=%d",
			sess.ID(), appID, msgID, len(payload))

		m.router.Route(sess, appID, msgID, payload)
	}
}

// removeSession은 세션을 맵에서 제거하고 종료 콜백을 호출한다.
// AI-NOTE-OWNER: 맵에서 이미 제거된 세션(= CloseAll이 먼저 처리한 세션)은
// 콜백을 호출하지 않는다. 이로써 cleanup이 정확히 1회만 실행된다.
// Close()는 sync.Once로 보호되므로 중복 호출해도 안전하다.
func (m *Manager) removeSession(sess *Session) {
	m.mu.Lock()
	_, exists := m.sessions[sess.ID()]
	if !exists {
		m.mu.Unlock()
		// AI-NOTE-OWNER: CloseAll()이 이미 이 세션을 처리함. 중복 콜백 방지.
		sess.Close() // sync.Once — 이미 닫혔으면 no-op
		return
	}
	delete(m.sessions, sess.ID())
	handlers := make([]SessionClosedHandler, len(m.onSessionClosed))
	copy(handlers, m.onSessionClosed)
	m.mu.Unlock()

	sess.Close()
	log.Printf("[세션] 해제됨: session=%d", sess.ID())

	for _, handler := range handlers {
		handler(sess)
	}
}

// CloseAll은 모든 활성 세션을 종료하고, 등록된 OnSessionClosed 콜백을 호출한다.
// AI-NOTE-OWNER: graceful shutdown 시 호출된다. 각 세션에 대해 종료 콜백까지
// 동기적으로 실행하여, 앱별 cleanup이 완료된 뒤 리턴한다.
func (m *Manager) CloseAll() {
	m.mu.Lock()
	sessions := make([]*Session, 0, len(m.sessions))
	for _, sess := range m.sessions {
		sessions = append(sessions, sess)
	}
	m.sessions = make(map[uint64]*Session)
	handlers := make([]SessionClosedHandler, len(m.onSessionClosed))
	copy(handlers, m.onSessionClosed)
	m.mu.Unlock()

	for _, sess := range sessions {
		sess.Close()
		log.Printf("[세션] 강제 종료: session=%d", sess.ID())

		for _, handler := range handlers {
			handler(sess)
		}
	}
}

// Count는 현재 활성 세션 수를 반환한다.
func (m *Manager) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.sessions)
}
