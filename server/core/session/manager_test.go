package session

import (
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go_tcp_server_framework/server/core/network"
	"go_tcp_server_framework/server/core/packet"
)

// AI-NOTE-OWNER: Manager 단위 테스트. net.Pipe()로 실제 TCP 없이 검증.

func TestManager_CloseAll_InvokesSessionClosedHandlers(t *testing.T) {
	router := packet.NewRouter()
	mgr := NewManager(router)

	var callCount int32
	var closedIDs sync.Map

	mgr.OnSessionClosed(func(sess *Session) {
		atomic.AddInt32(&callCount, 1)
		closedIDs.Store(sess.ID(), true)
	})

	// 세션 3개를 직접 생성하여 맵에 등록
	const numSessions = 3
	sessionIDs := make([]uint64, numSessions)
	for i := 0; i < numSessions; i++ {
		c1, c2 := net.Pipe()
		defer c1.Close()
		defer c2.Close()

		conn := network.NewConnection(c1)
		sess := NewSession(conn)
		sessionIDs[i] = sess.ID()

		mgr.mu.Lock()
		mgr.sessions[sess.ID()] = sess
		mgr.mu.Unlock()
	}

	if mgr.Count() != numSessions {
		t.Fatalf("세션 수 불일치: got=%d, want=%d", mgr.Count(), numSessions)
	}

	mgr.CloseAll()

	// 모든 세션이 맵에서 제거되었는지 확인
	if mgr.Count() != 0 {
		t.Errorf("CloseAll 후 세션 수가 0이 아님: %d", mgr.Count())
	}

	// OnSessionClosed 콜백이 모든 세션에 대해 호출되었는지 확인
	gotCount := atomic.LoadInt32(&callCount)
	if gotCount != numSessions {
		t.Errorf("콜백 호출 횟수 불일치: got=%d, want=%d", gotCount, numSessions)
	}

	for _, id := range sessionIDs {
		if _, ok := closedIDs.Load(id); !ok {
			t.Errorf("세션 %d에 대한 콜백이 호출되지 않음", id)
		}
	}
}

// AI-NOTE-OWNER: Reviewer 요구 — 실제 HandleConnection 고루틴이 돌고 있는 세션에 대해
// CloseAll() 호출 시 각 세션의 callback이 정확히 1회만 호출되는지 검증.
// CloseAll()이 conn을 닫으면 readLoop가 에러로 종료 → removeSession 호출인데,
// removeSession은 맵에서 이미 제거된 세션의 콜백을 스킵해야 한다.
func TestManager_CloseAll_DoesNotDoubleInvokeSessionClosedHandlers(t *testing.T) {
	router := packet.NewRouter()
	mgr := NewManager(router)

	var callCount int32
	mgr.OnSessionClosed(func(sess *Session) {
		atomic.AddInt32(&callCount, 1)
	})

	// 실제 HandleConnection 고루틴이 도는 세션 2개 생성
	const numSessions = 2
	serverConns := make([]net.Conn, numSessions)
	clientConns := make([]net.Conn, numSessions)
	ready := make(chan struct{}, numSessions)

	for i := 0; i < numSessions; i++ {
		c1, c2 := net.Pipe()
		serverConns[i] = c1
		clientConns[i] = c2

		conn := network.NewConnection(c1)
		go func() {
			ready <- struct{}{}
			mgr.HandleConnection(conn)
		}()
	}

	// 모든 고루틴이 시작될 때까지 대기
	for i := 0; i < numSessions; i++ {
		<-ready
	}

	// HandleConnection이 readLoop에 진입할 시간
	// (Pipe는 즉시 block되므로 짧은 sleep이면 충분)
	time.Sleep(50 * time.Millisecond)

	// CloseAll 호출 — 세션을 맵에서 제거하고 conn을 닫음
	mgr.CloseAll()

	// readLoop 고루틴이 종료될 시간
	time.Sleep(100 * time.Millisecond)

	// 클라이언트 쪽도 정리
	for _, c := range clientConns {
		c.Close()
	}

	// 콜백이 정확히 numSessions회만 호출되었는지 확인 (중복 없음)
	gotCount := atomic.LoadInt32(&callCount)
	if int(gotCount) != numSessions {
		t.Errorf("콜백 호출 횟수 불일치 (중복 의심): got=%d, want=%d", gotCount, numSessions)
	}
}
