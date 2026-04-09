package server_test

import (
	"encoding/binary"
	"net"
	"sync/atomic"
	"testing"
	"time"

	flatbuffers "github.com/google/flatbuffers/go"
	"go_tcp_server_framework/server/apps/echo"
	"go_tcp_server_framework/server/core/app"
	"go_tcp_server_framework/server/core/network"
	"go_tcp_server_framework/server/core/packet"
	"go_tcp_server_framework/server/core/session"

	echofb "go_tcp_server_framework/server/apps/echo/schemas/generated"
)

// AI-NOTE-OWNER: 통합 테스트 — 전체 서버 스택을 기동하고 TCP 클라이언트로 검증.
// :0으로 바인딩하여 임의 포트를 할당받아 테스트 격리.

// startTestServer는 임의 포트에 서버를 시작하고, 주소와 정리 함수를 반환한다.
func startTestServer(t *testing.T) (addr string, cleanup func()) {
	t.Helper()

	router := packet.NewRouter()
	mgr := session.NewManager(router)
	registry := app.NewRegistry(router, mgr)
	registry.Register(echo.New())

	listener := network.NewListener(":0", mgr.HandleConnection)

	started := make(chan struct{})
	go func() {
		// Listener.Start 내부에서 net.Listen 후 로그를 찍으므로,
		// Addr()가 유효해지기까지 약간의 시간이 필요
		close(started)
		listener.Start()
	}()

	<-started
	// Addr()가 유효해질 때까지 짧은 대기
	time.Sleep(50 * time.Millisecond)

	return listener.Addr().String(), func() {
		listener.Close()
		mgr.CloseAll()
	}
}

// sendEnvelope는 TCP 연결에 길이 prefix + Envelope을 전송한다.
func sendEnvelope(conn net.Conn, data []byte) error {
	var buf [4]byte
	binary.BigEndian.PutUint32(buf[:], uint32(len(data)))
	if _, err := conn.Write(buf[:]); err != nil {
		return err
	}
	_, err := conn.Write(data)
	return err
}

// readEnvelope는 TCP 연결에서 길이 prefix + Envelope을 읽는다.
func readEnvelope(conn net.Conn) ([]byte, error) {
	var buf [4]byte
	if _, err := conn.Read(buf[:]); err != nil {
		return nil, err
	}
	length := binary.BigEndian.Uint32(buf[:])
	data := make([]byte, length)
	total := 0
	for total < int(length) {
		n, err := conn.Read(data[total:])
		if err != nil {
			return nil, err
		}
		total += n
	}
	return data, nil
}

func buildEchoRequest(msg string) []byte {
	builder := flatbuffers.NewBuilder(128)
	msgOffset := builder.CreateString(msg)
	echofb.EchoRequestStart(builder)
	echofb.EchoRequestAddMessage(builder, msgOffset)
	req := echofb.EchoRequestEnd(builder)
	builder.Finish(req)
	return builder.FinishedBytes()
}

func TestIntegration_EchoRoundTrip(t *testing.T) {
	addr, cleanup := startTestServer(t)
	defer cleanup()

	// TCP 연결
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("서버 연결 실패: %v", err)
	}
	defer conn.Close()

	// EchoRequest 전송
	testMsg := "Hello, TCP Framework!"
	reqPayload := buildEchoRequest(testMsg)
	envelope := packet.BuildEnvelope(echo.AppID, echo.MsgIDEcho, reqPayload)

	if err := sendEnvelope(conn, envelope); err != nil {
		t.Fatalf("Envelope 전송 실패: %v", err)
	}

	// 응답 수신
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	respData, err := readEnvelope(conn)
	if err != nil {
		t.Fatalf("Envelope 수신 실패: %v", err)
	}

	// Envelope 파싱
	appID, msgID, payload, parseErr := packet.ParseEnvelope(respData)
	if parseErr != nil {
		t.Fatalf("Envelope 파싱 실패: %v", parseErr)
	}
	if appID != echo.AppID {
		t.Errorf("응답 app_id 불일치: got=%d, want=%d", appID, echo.AppID)
	}
	if msgID != echo.MsgIDEcho {
		t.Errorf("응답 message_id 불일치: got=%d, want=%d", msgID, echo.MsgIDEcho)
	}

	// EchoResponse 파싱
	resp := echofb.GetRootAsEchoResponse(payload, 0)
	gotMsg := string(resp.Message())
	if gotMsg != testMsg {
		t.Errorf("Echo 응답 불일치: got=%s, want=%s", gotMsg, testMsg)
	}
}

func TestIntegration_MultipleClients(t *testing.T) {
	addr, cleanup := startTestServer(t)
	defer cleanup()

	// 2개 동시 클라이언트
	for i := 0; i < 2; i++ {
		conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
		if err != nil {
			t.Fatalf("클라이언트 %d 연결 실패: %v", i, err)
		}
		defer conn.Close()

		msg := "client_" + string(rune('A'+i))
		reqPayload := buildEchoRequest(msg)
		envelope := packet.BuildEnvelope(echo.AppID, echo.MsgIDEcho, reqPayload)

		if err := sendEnvelope(conn, envelope); err != nil {
			t.Fatalf("클라이언트 %d 전송 실패: %v", i, err)
		}

		conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		respData, err := readEnvelope(conn)
		if err != nil {
			t.Fatalf("클라이언트 %d 수신 실패: %v", i, err)
		}

		_, _, payload, pErr := packet.ParseEnvelope(respData)
		if pErr != nil {
			t.Fatalf("클라이언트 %d Envelope 파싱 실패: %v", i, pErr)
		}
		resp := echofb.GetRootAsEchoResponse(payload, 0)
		if string(resp.Message()) != msg {
			t.Errorf("클라이언트 %d Echo 불일치: got=%s, want=%s", i, string(resp.Message()), msg)
		}
	}
}

func TestIntegration_UnregisteredAppID(t *testing.T) {
	addr, cleanup := startTestServer(t)
	defer cleanup()

	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("서버 연결 실패: %v", err)
	}
	defer conn.Close()

	// 미등록 app_id=99 전송
	envelope := packet.BuildEnvelope(99, 1, []byte("test"))
	if err := sendEnvelope(conn, envelope); err != nil {
		t.Fatalf("전송 실패: %v", err)
	}

	// 미등록 app_id에 대한 응답은 없어야 하고 (무시), 연결은 유지되어야 함
	// 연결 유지 확인: 유효한 Echo 요청을 보내 응답이 오는지 확인
	reqPayload := buildEchoRequest("still alive")
	echoEnvelope := packet.BuildEnvelope(echo.AppID, echo.MsgIDEcho, reqPayload)

	if err := sendEnvelope(conn, echoEnvelope); err != nil {
		t.Fatalf("Echo 전송 실패: %v", err)
	}

	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	respData, err := readEnvelope(conn)
	if err != nil {
		t.Fatalf("연결이 끊어짐 (미등록 app_id 후에도 연결 유지되어야 함): %v", err)
	}

	_, _, payload, pErr2 := packet.ParseEnvelope(respData)
	if pErr2 != nil {
		t.Fatalf("Envelope 파싱 실패: %v", pErr2)
	}
	resp := echofb.GetRootAsEchoResponse(payload, 0)
	if string(resp.Message()) != "still alive" {
		t.Errorf("Echo 불일치: got=%s, want=still alive", string(resp.Message()))
	}
}

// AI-NOTE-OWNER: Reviewer 요구 — malformed Envelope이 서버를 crash하지 않고,
// 이후 정상 요청이 계속 처리되는지 검증.
func TestIntegration_MalformedEnvelope_DoesNotCrashServer(t *testing.T) {
	addr, cleanup := startTestServer(t)
	defer cleanup()

	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("서버 연결 실패: %v", err)
	}
	defer conn.Close()

	// 길이 prefix는 정상이고 body는 깨진 Envelope (쓰레기 바이트)
	garbage := []byte{0xDE, 0xAD, 0xBE, 0xEF, 0x00, 0x11, 0x22, 0x33, 0xFF, 0xFF}
	if err := sendEnvelope(conn, garbage); err != nil {
		t.Fatalf("malformed 전송 실패: %v", err)
	}

	// 서버가 살아 있는지 확인: 정상 Echo 요청
	time.Sleep(50 * time.Millisecond) // 서버가 malformed 처리할 시간
	reqPayload := buildEchoRequest("after malformed")
	echoEnvelope := packet.BuildEnvelope(echo.AppID, echo.MsgIDEcho, reqPayload)

	if err := sendEnvelope(conn, echoEnvelope); err != nil {
		t.Fatalf("Echo 전송 실패 (malformed 후): %v", err)
	}

	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	respData, err := readEnvelope(conn)
	if err != nil {
		t.Fatalf("서버가 malformed envelope 후 죽었음: %v", err)
	}

	_, _, pl, pErr := packet.ParseEnvelope(respData)
	if pErr != nil {
		t.Fatalf("응답 파싱 실패: %v", pErr)
	}
	respObj := echofb.GetRootAsEchoResponse(pl, 0)
	if string(respObj.Message()) != "after malformed" {
		t.Errorf("Echo 불일치: got=%s, want=after malformed", string(respObj.Message()))
	}
}

// AI-NOTE-OWNER: Reviewer 요구 — EchoRequest가 아닌 payload를 app_id=1/message_id=1로 보내면
// ErrorResponse가 와야 하고, 연결은 유지되어야 한다.
func TestIntegration_InvalidEchoPayload_ReturnsErrorResponse(t *testing.T) {
	addr, cleanup := startTestServer(t)
	defer cleanup()

	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("서버 연결 실패: %v", err)
	}
	defer conn.Close()

	// EchoRequest가 아닌 쓰레기 payload를 Echo 핸들러로 전송
	badPayload := []byte{0xFF, 0xFE, 0xFD, 0xFC, 0xFB, 0xFA, 0x00, 0x00}
	envelope := packet.BuildEnvelope(echo.AppID, echo.MsgIDEcho, badPayload)
	if err := sendEnvelope(conn, envelope); err != nil {
		t.Fatalf("전송 실패: %v", err)
	}

	// ErrorResponse 수신 (app_id=0, message_id=0)
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	respData, err := readEnvelope(conn)
	if err != nil {
		t.Fatalf("ErrorResponse 수신 실패: %v", err)
	}

	appID, msgID, errPayload, pErr := packet.ParseEnvelope(respData)
	if pErr != nil {
		t.Fatalf("ErrorResponse Envelope 파싱 실패: %v", pErr)
	}
	if appID != 0 || msgID != 0 {
		t.Errorf("ErrorResponse app_id/message_id 불일치: got=(%d,%d), want=(0,0)", appID, msgID)
	}
	code, msg := packet.ParseErrorResponse(errPayload)
	if code != -1 {
		t.Errorf("ErrorResponse code 불일치: got=%d, want=-1", code)
	}
	if msg == "" {
		t.Error("ErrorResponse message가 비어있음")
	}

	// 연결 유지 확인
	reqPayload := buildEchoRequest("still alive after error")
	echoEnvelope := packet.BuildEnvelope(echo.AppID, echo.MsgIDEcho, reqPayload)
	if err := sendEnvelope(conn, echoEnvelope); err != nil {
		t.Fatalf("후속 Echo 전송 실패: %v", err)
	}

	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	echoResp, err := readEnvelope(conn)
	if err != nil {
		t.Fatalf("후속 Echo 수신 실패 (ErrorResponse 후 연결이 끊어짐): %v", err)
	}

	_, _, pl, pErr2 := packet.ParseEnvelope(echoResp)
	if pErr2 != nil {
		t.Fatalf("후속 Echo 파싱 실패: %v", pErr2)
	}
	echoRespObj := echofb.GetRootAsEchoResponse(pl, 0)
	if string(echoRespObj.Message()) != "still alive after error" {
		t.Errorf("후속 Echo 불일치: got=%s", string(echoRespObj.Message()))
	}
}

// AI-NOTE-OWNER: Reviewer 요구 — shutdown 시 앱 OnSessionClosed가 세션당 정확히 1회만
// 호출되는지 end-to-end 검증. CloseAll이 conn을 닫으면 readLoop가 에러로 종료되어
// removeSession을 호출하는데, 이때 중복 콜백이 발생하면 안 된다.
func TestIntegration_Shutdown_DoesNotDoubleCloseOrDoubleCleanup(t *testing.T) {
	router := packet.NewRouter()
	mgr := session.NewManager(router)

	var cleanupCount int32
	// 앱 콜백 대신 직접 OnSessionClosed 등록
	mgr.OnSessionClosed(func(sess *session.Session) {
		atomic.AddInt32(&cleanupCount, 1)
	})

	registry := app.NewRegistry(router, mgr)
	registry.Register(echo.New())

	listener := network.NewListener(":0", mgr.HandleConnection)
	started := make(chan struct{})
	go func() {
		close(started)
		listener.Start()
	}()
	<-started
	time.Sleep(50 * time.Millisecond)
	addr := listener.Addr().String()

	// 클라이언트 2개 연결
	const numClients = 2
	conns := make([]net.Conn, numClients)
	for i := 0; i < numClients; i++ {
		c, err := net.DialTimeout("tcp", addr, 2*time.Second)
		if err != nil {
			t.Fatalf("클라이언트 %d 연결 실패: %v", i, err)
		}
		conns[i] = c
	}

	// 세션이 등록될 시간
	time.Sleep(50 * time.Millisecond)

	// shutdown: listener 닫기 → CloseAll
	listener.Close()
	mgr.CloseAll()

	// readLoop 고루틴이 종료될 시간
	time.Sleep(200 * time.Millisecond)

	// 클라이언트 정리
	for _, c := range conns {
		c.Close()
	}

	// AI-NOTE-OWNER: 직접 등록한 콜백(1개) × 세션 수(2) = 2.
	// Echo 앱도 registry에서 OnSessionClosed를 등록하므로, 총 콜백 등록 수는 2개.
	// 하지만 cleanupCount는 우리가 직접 등록한 콜백만 카운트하므로
	// 정확히 numClients(2)여야 한다. 중복이면 >2.
	gotCount := atomic.LoadInt32(&cleanupCount)
	if int(gotCount) != numClients {
		t.Errorf("OnSessionClosed 중복 호출: got=%d, want=%d", gotCount, numClients)
	}
}
