package network

import (
	"log"
	"net"
)

// ConnHandler는 새 연결이 수락될 때 호출되는 콜백 타입이다.
type ConnHandler func(conn *Connection)

// Listener는 TCP 연결을 수락하고 ConnHandler에 전달한다.
type Listener struct {
	addr     string
	listener net.Listener
	handler  ConnHandler
}

// NewListener는 지정 주소에서 수신하는 Listener를 생성한다.
func NewListener(addr string, handler ConnHandler) *Listener {
	return &Listener{
		addr:    addr,
		handler: handler,
	}
}

// Start는 TCP 리스너를 시작하고 연결 수락 루프를 실행한다.
// AI-NOTE-OWNER: 블로킹 루프 — 별도 고루틴에서 호출하거나, 서버 메인에서 마지막에 호출.
// 리스너가 Close되면 루프가 종료된다.
func (l *Listener) Start() error {
	var err error
	l.listener, err = net.Listen("tcp", l.addr)
	if err != nil {
		return err
	}

	log.Printf("Listening on %s", l.addr)

	for {
		conn, err := l.listener.Accept()
		if err != nil {
			// 리스너가 닫힌 경우 정상 종료
			select {
			default:
				log.Printf("연결 수락 에러: %v", err)
			}
			return err
		}

		wrapped := NewConnection(conn)
		go l.handler(wrapped)
	}
}

// Close는 리스너를 닫아 Accept 루프를 종료시킨다.
func (l *Listener) Close() error {
	if l.listener != nil {
		return l.listener.Close()
	}
	return nil
}

// Addr는 리스너의 실제 바인딩 주소를 반환한다.
// AI-NOTE-OWNER: 테스트에서 :0 으로 바인딩 후 실제 포트를 알아내기 위해 사용.
func (l *Listener) Addr() net.Addr {
	if l.listener != nil {
		return l.listener.Addr()
	}
	return nil
}
