// Package app은 앱 플러그인 인터페이스와 등록소를 정의한다.
package app

import (
	"fmt"
	"log"

	"go_tcp_server_framework/server/core/packet"
	"go_tcp_server_framework/server/core/session"
)

// App은 앱 플러그인이 구현해야 하는 인터페이스이다.
// AI-NOTE-OWNER: 새 앱 추가 시 이 인터페이스를 구현하고 main.go에서 등록한다.
type App interface {
	// AppID는 앱의 고유 식별자를 반환한다. 1 이상이어야 한다 (0은 시스템 예약).
	AppID() uint16

	// Handlers는 message_id별 핸들러 맵을 반환한다.
	Handlers() map[uint16]packet.HandlerFunc

	// OnSessionClosed는 세션 종료 시 호출된다. 빈 구현 가능.
	OnSessionClosed(session *session.Session)
}

// Registry는 앱 플러그인들을 관리하는 등록소이다.
type Registry struct {
	apps   map[uint16]App
	router *packet.Router
	mgr    *session.Manager
}

// NewRegistry는 Router와 SessionManager에 연동되는 Registry를 생성한다.
func NewRegistry(router *packet.Router, mgr *session.Manager) *Registry {
	return &Registry{
		apps:   make(map[uint16]App),
		router: router,
		mgr:    mgr,
	}
}

// Register는 앱을 등록하고 핸들러를 라우터에 등록한다.
// AI-NOTE-OWNER: 동일 app_id 중복 등록 시 panic. 서버 시작 전 main.go에서 호출.
func (r *Registry) Register(app App) {
	id := app.AppID()

	if id == 0 {
		panic("app_id 0은 시스템 예약이다. 앱은 1 이상의 ID를 사용해야 한다")
	}

	if existing, ok := r.apps[id]; ok {
		panic(fmt.Sprintf("app_id %d 중복 등록: 기존=%T, 신규=%T", id, existing, app))
	}

	r.apps[id] = app

	// 핸들러 등록
	for msgID, handler := range app.Handlers() {
		r.router.Register(id, msgID, handler)
	}

	// 세션 종료 콜백 등록
	appRef := app // 클로저 캡처
	r.mgr.OnSessionClosed(func(sess *session.Session) {
		appRef.OnSessionClosed(sess)
	})

	log.Printf("[앱] 등록됨: app_id=%d, type=%T", id, app)
}
