// Package session은 클라이언트 세션의 생명주기를 관리한다.
package session

import (
	"log"
	"sync"
	"sync/atomic"
	"time"

	"go_tcp_server_framework/server/core/network"
	"go_tcp_server_framework/server/core/packet"
)

// AI-NOTE-OWNER: 세션 ID는 자동증가 방식. 서버 재시작 시 1부터 다시 시작.
var nextSessionID uint64

// Session은 하나의 TCP 클라이언트 연결을 나타낸다.
// AI-NOTE-OWNER: closeOnce로 Close()가 정확히 1회만 실행되도록 보장한다.
// shutdown 시 CloseAll()과 readLoop 종료 후 removeSession()이 동시에
// 같은 세션을 닫으려 해도 실제 conn.Close()는 1번만 호출된다.
type Session struct {
	id        uint64
	conn      *network.Connection
	createdAt time.Time
	closeOnce sync.Once
}

// NewSession은 Connection을 래핑한 새 Session을 생성한다.
func NewSession(conn *network.Connection) *Session {
	return &Session{
		id:        atomic.AddUint64(&nextSessionID, 1),
		conn:      conn,
		createdAt: time.Now(),
	}
}

// ID는 세션의 고유 식별자를 반환한다.
func (s *Session) ID() uint64 {
	return s.id
}

// CreatedAt은 세션 생성 시각을 반환한다.
func (s *Session) CreatedAt() time.Time {
	return s.createdAt
}

// Send는 app_id, message_id, payload로 Envelope을 생성하여 클라이언트에 전송한다.
func (s *Session) Send(appID uint16, msgID uint16, payload []byte) error {
	data := packet.BuildEnvelope(appID, msgID, payload)
	return s.conn.WriteEnvelope(data)
}

// Close는 세션의 TCP 연결을 종료한다. sync.Once로 정확히 1회만 실행된다.
func (s *Session) Close() {
	s.closeOnce.Do(func() {
		if err := s.conn.Close(); err != nil {
			log.Printf("[세션] 닫기 실패: session=%d, err=%v", s.id, err)
		}
	})
}

// ReadEnvelope는 Connection으로부터 Envelope 바이트를 읽어 반환한다.
func (s *Session) ReadEnvelope() ([]byte, error) {
	return s.conn.ReadEnvelope()
}

// RemoteAddr는 클라이언트의 원격 주소 문자열을 반환한다.
func (s *Session) RemoteAddr() string {
	return s.conn.RemoteAddr().String()
}
