// Package echo는 Echo 앱 플러그인을 구현한다.
// 클라이언트가 보낸 메시지를 그대로 돌려주는 테스트용 앱이다.
package echo

import (
	"go_tcp_server_framework/server/core/packet"
	"go_tcp_server_framework/server/core/session"
)

// AI-NOTE-OWNER: Echo 앱 ID는 1로 고정. 시스템 예약 0과 구분.
const AppID uint16 = 1

const (
	MsgIDEcho uint16 = 1 // EchoRequest/EchoResponse
)

// EchoApp은 App 인터페이스를 구현하는 Echo 앱이다.
type EchoApp struct{}

// New는 EchoApp 인스턴스를 생성한다.
func New() *EchoApp {
	return &EchoApp{}
}

// AppID는 Echo 앱의 식별자(1)를 반환한다.
func (a *EchoApp) AppID() uint16 {
	return AppID
}

// Handlers는 Echo 앱의 핸들러 맵을 반환한다.
func (a *EchoApp) Handlers() map[uint16]packet.HandlerFunc {
	return map[uint16]packet.HandlerFunc{
		MsgIDEcho: HandleEcho,
	}
}

// OnSessionClosed는 세션 종료 시 호출된다. Echo 앱은 별도 정리 작업 없음.
func (a *EchoApp) OnSessionClosed(sess *session.Session) {
	// Echo 앱은 세션별 상태를 관리하지 않으므로 빈 구현
}
