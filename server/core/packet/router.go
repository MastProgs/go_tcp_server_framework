package packet

import (
	"fmt"
	"log"
	"sync"
)

// HandlerFunc는 앱 핸들러 함수 시그니처이다.
// session 인터페이스를 통해 응답을 전송한다.
type HandlerFunc func(session Session, payload []byte) error

// Session은 패킷 라우터가 핸들러에 전달하는 세션 인터페이스이다.
// AI-NOTE-OWNER: core/session 패키지와의 순환 참조를 피하기 위해 인터페이스로 정의.
type Session interface {
	ID() uint64
	Send(appID uint16, msgID uint16, payload []byte) error
	Close()
}

// Router는 app_id + message_id 조합으로 핸들러를 라우팅한다.
type Router struct {
	mu       sync.RWMutex
	handlers map[uint16]map[uint16]HandlerFunc // app_id -> message_id -> handler
}

// NewRouter는 빈 라우팅 테이블을 가진 Router를 생성한다.
func NewRouter() *Router {
	return &Router{
		handlers: make(map[uint16]map[uint16]HandlerFunc),
	}
}

// Register는 app_id, message_id에 대한 핸들러를 등록한다.
func (r *Router) Register(appID uint16, msgID uint16, handler HandlerFunc) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.handlers[appID]; !ok {
		r.handlers[appID] = make(map[uint16]HandlerFunc)
	}
	r.handlers[appID][msgID] = handler
}

// Route는 수신된 패킷을 적절한 핸들러에 전달한다.
// AI-NOTE-OWNER: 미등록 app_id/message_id → 경고 로그, 패킷 무시, 연결 유지.
// 핸들러 에러 → ErrorResponse 자동 전송 (app_id=0, message_id=0, code=-1).
func (r *Router) Route(session Session, appID uint16, msgID uint16, payload []byte) {
	r.mu.RLock()
	appHandlers, ok := r.handlers[appID]
	if !ok {
		r.mu.RUnlock()
		log.Printf("[경고] 미등록 app_id: %d (session=%d)", appID, session.ID())
		return
	}

	handler, ok := appHandlers[msgID]
	r.mu.RUnlock()

	if !ok {
		log.Printf("[경고] 미등록 message_id: app_id=%d, message_id=%d (session=%d)", appID, msgID, session.ID())
		return
	}

	// AI-NOTE-OWNER: 핸들러 내부 panic도 잡아서 서버 프로세스가 죽지 않도록 한다.
	// malformed payload가 들어오면 FlatBuffers reader가 panic할 수 있다.
	var handlerErr error
	func() {
		defer func() {
			if r := recover(); r != nil {
				handlerErr = fmt.Errorf("handler panic: %v", r)
			}
		}()
		handlerErr = handler(session, payload)
	}()

	if handlerErr != nil {
		log.Printf("[에러] 핸들러 실패: app_id=%d, message_id=%d, session=%d, err=%v", appID, msgID, session.ID(), handlerErr)

		// AI-NOTE-OWNER: ErrorResponse 자동 전송 (app_id=0, message_id=0, code=-1).
		// session.Send가 내부에서 Envelope을 빌드하므로, payload만 전달하면 된다.
		errPayload := BuildErrorResponse(-1, fmt.Sprintf("handler error: %v", handlerErr))
		if sendErr := session.Send(0, 0, errPayload); sendErr != nil {
			log.Printf("[에러] ErrorResponse 전송 실패: session=%d, err=%v", session.ID(), sendErr)
		}
	}
}
