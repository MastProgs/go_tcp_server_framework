package echo

import (
	"fmt"
	"log"

	"go_tcp_server_framework/server/core/packet"

	flatbuffers "github.com/google/flatbuffers/go"

	fb "go_tcp_server_framework/server/apps/echo/schemas/generated"
)

// HandleEcho는 EchoRequest를 받아 동일 메시지로 EchoResponse를 반환한다.
// AI-NOTE-OWNER: payload → EchoRequest 디코딩 → message 추출 → EchoResponse 생성 → Send.
func HandleEcho(session packet.Session, payload []byte) error {
	if len(payload) == 0 {
		return fmt.Errorf("빈 payload")
	}

	// EchoRequest 디코딩
	req := fb.GetRootAsEchoRequest(payload, 0)

	// byte 형태로 msg 반환
	msg := req.Message()
	if msg == nil {
		return fmt.Errorf("EchoRequest.message가 nil")
	}

	// string 으로 msg 강제 캐스팅
	log.Printf("[Echo] 수신: session=%d, message=%s", session.ID(), string(msg))

	// EchoResponse 생성
	builder := flatbuffers.NewBuilder(256)
	msgOffset := builder.CreateByteString(msg)
	fb.EchoResponseStart(builder)
	fb.EchoResponseAddMessage(builder, msgOffset)
	resp := fb.EchoResponseEnd(builder)
	builder.Finish(resp)

	respBytes := builder.FinishedBytes()

	return session.Send(AppID, MsgIDEcho, respBytes)
}
