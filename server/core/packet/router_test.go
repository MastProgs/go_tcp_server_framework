package packet

import (
	"errors"
	"sync"
	"testing"
)

// mockSession은 테스트용 Session 인터페이스 구현이다.
type mockSession struct {
	id       uint64
	mu       sync.Mutex
	sent     []sentPacket
	closed   bool
}

type sentPacket struct {
	appID   uint16
	msgID   uint16
	payload []byte
}

func (m *mockSession) ID() uint64 { return m.id }

func (m *mockSession) Send(appID uint16, msgID uint16, payload []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	// payload 복사 (원본 바이트 슬라이스가 재사용될 수 있으므로)
	p := make([]byte, len(payload))
	copy(p, payload)
	m.sent = append(m.sent, sentPacket{appID: appID, msgID: msgID, payload: p})
	return nil
}

func (m *mockSession) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
}

func TestRouter_Route_Success(t *testing.T) {
	router := NewRouter()
	called := false

	router.Register(1, 1, func(session Session, payload []byte) error {
		called = true
		if string(payload) != "test" {
			t.Errorf("payload 불일치: got=%s, want=test", string(payload))
		}
		return nil
	})

	sess := &mockSession{id: 1}
	router.Route(sess, 1, 1, []byte("test"))

	if !called {
		t.Error("핸들러가 호출되지 않음")
	}
}

func TestRouter_Route_UnregisteredApp(t *testing.T) {
	// 미등록 app_id는 경고 로그만 남기고 패킷 무시
	router := NewRouter()
	sess := &mockSession{id: 1}

	// 패닉 없이 정상 실행되어야 함
	router.Route(sess, 99, 1, []byte("test"))
}

func TestRouter_Route_UnregisteredMessage(t *testing.T) {
	// 등록된 app이지만 미등록 message_id
	router := NewRouter()
	router.Register(1, 1, func(session Session, payload []byte) error {
		return nil
	})

	sess := &mockSession{id: 1}
	router.Route(sess, 1, 99, []byte("test"))
}

func TestRouter_Route_HandlerError_SendsErrorResponse(t *testing.T) {
	router := NewRouter()

	router.Register(1, 1, func(session Session, payload []byte) error {
		return errors.New("test handler error")
	})

	sess := &mockSession{id: 1}
	router.Route(sess, 1, 1, []byte("test"))

	sess.mu.Lock()
	defer sess.mu.Unlock()

	if len(sess.sent) == 0 {
		t.Fatal("ErrorResponse가 전송되지 않음")
	}

	// ErrorResponse는 app_id=0, message_id=0으로 전송됨
	if sess.sent[0].appID != 0 || sess.sent[0].msgID != 0 {
		t.Errorf("ErrorResponse app_id/message_id 불일치: got=(%d,%d), want=(0,0)",
			sess.sent[0].appID, sess.sent[0].msgID)
	}

	// payload에서 ErrorResponse 디코딩
	code, msg := ParseErrorResponse(sess.sent[0].payload)
	if code != -1 {
		t.Errorf("ErrorResponse code 불일치: got=%d, want=-1", code)
	}
	if msg == "" {
		t.Error("ErrorResponse message가 비어있음")
	}
}
